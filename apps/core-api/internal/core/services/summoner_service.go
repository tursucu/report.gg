package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/tursucu/report.gg/apps/core-api/internal/adapters/riot"
	"github.com/tursucu/report.gg/apps/core-api/internal/core/domain"
	"github.com/tursucu/report.gg/apps/core-api/internal/core/ports"
)

type SummonerService struct {
	riotClient   *riot.Client
	matchRepo    ports.MatchRepository
	summonerRepo ports.SummonerRepository
}

func NewSummonerService(riotClient *riot.Client, matchRepo ports.MatchRepository, summonerRepo ports.SummonerRepository) *SummonerService {
	return &SummonerService{
		riotClient:   riotClient,
		matchRepo:    matchRepo,
		summonerRepo: summonerRepo,
	}
}

func (s *SummonerService) GetSummoner(region, gameName, tagLine string) (*domain.Summoner, error) {
	// 1. Try to find in DB first (Cache-First)
	ctx := context.Background()
	cachedSummoner, err := s.summonerRepo.FindByRiotID(ctx, gameName, tagLine)
	if err == nil && cachedSummoner != nil {
		// Found in DB, fetch matches from DB
		// Limit 20 for now as per MVP
		matches, err := s.matchRepo.GetMatchesByPuuid(ctx, cachedSummoner.Puuid, 20, 0)
		if err == nil {
			cachedSummoner.Matches = matches // Assign matches

			// Calculate simplistic stats if needed, or rely on stored?
			// For now, we are not storing computed stats in DB separately or they are part of Summoner struct?
			// Summoner struct HAS RGGScore, WinRate etc.
			// Ideally these should be stored/retrieved.
			// Since MongoSummonerRepo stores the whole struct, we should have them.
			// One catch: Matches are NOT stored inside Summoner document usually if we use references,
			// but here we are Just assigning them back.

			return cachedSummoner, nil
		}
		// If getting matches failed, maybe fall back to Riot or just return summoner without matches?
		// Let's fall back to full fetch if something is weird, or just return what we have.
		fmt.Printf("Warning: Failed to fetch matches for cached summoner: %v\n", err)
	}

	// 2. Not in DB (or forced update logic handled elsewhere), Fetch from Riot
	// Get Account (PUUID)
	account, err := s.riotClient.GetAccountByRiotId(region, gameName, tagLine)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	// Get Summoner Details (Level, Icon)
	summonerDetails, err := s.riotClient.GetSummonerByPuuid(region, account.Puuid)
	if err != nil {
		return nil, fmt.Errorf("failed to get summoner details: %w", err)
	}

	// Get Match IDs
	matchIds, err := s.riotClient.GetMatchIds(region, account.Puuid, 0, 20)
	if err != nil {
		return nil, fmt.Errorf("failed to get match ids: %w", err)
	}

	// Fetch Match Details
	matches, wins, _ := s.fetchMatchDetails(region, account.Puuid, matchIds)

	// Calculate Stats
	totalMatches := len(matches)
	var winRate float64

	if totalMatches > 0 {
		winRate = float64(wins) / float64(totalMatches) * 100
	}

	// Mocking complex RGG Score / Performance for MVP since logic is complex
	score := 85.5 // Placeholder
	gpi := domain.GPI{
		Versatility:   7.5,
		Consistency:   8.0,
		Aggression:    6.5,
		Vision:        4.0,
		Fighting:      7.0,
		Farming:       8.5,
		Survivability: 6.0,
		Objectives:    5.5,
	}

	perfOverview := &domain.PerformanceOverview{
		Score:                score,
		GoldDifferenceAt15:   1200,
		GoldShare:            0.24,
		DamageShare:          0.28,
		SoloDeaths:           2,
		SoloKills:            4,
		VisionScore:          15,
		MainRole:             "JUNGLE", // Simplification
		TotalMatchesAnalyzed: totalMatches,
	}

	// Initial Save timestamp
	now := time.Now()

	summoner := &domain.Summoner{
		Puuid:               account.Puuid,
		GameName:            account.GameName,
		TagLine:             account.TagLine,
		Region:              region,
		ProfileIconId:       summonerDetails.ProfileIconId,
		SummonerLevel:       summonerDetails.SummonerLevel,
		LastUpdated:         &now,
		Score:               &score,
		RGGScore:            &domain.RGGScore{Score: score, GPI: gpi},
		WinRate:             &winRate,
		Matches:             matches,
		PerformanceOverview: perfOverview,
	}

	// 3. Persist Data (Cache for next time)
	go func(sum *domain.Summoner, matchList []*domain.Match) {
		saveCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Save Matches
		if len(matchList) > 0 {
			if err := s.matchRepo.SaveBatch(saveCtx, matchList); err != nil {
				fmt.Printf("Error saving matches: %v\n", err)
			}
		}

		// Save Summoner
		if err := s.summonerRepo.Save(saveCtx, sum); err != nil {
			fmt.Printf("Error saving summoner: %v\n", err)
		}
	}(summoner, matches)

	return summoner, nil
}

func (s *SummonerService) GetMatches(region, puuid string, start, count int) ([]*domain.Match, error) {
	// Try DB first?
	// For now, let's keep it simple: API -> DB (if update)
	// But GetMatches is usually called for pagination.
	// Let's implement Hybrid:
	// 1. Check DB for matches in range?
	// 2. If missing, fetch from API?
	// Complicated. Let's stick to API for pagination for now,
	// OR implement `UpdateSummoner` which is what was requested.

	matchIds, err := s.riotClient.GetMatchIds(region, puuid, start, count)
	if err != nil {
		return nil, fmt.Errorf("failed to get match ids: %w", err)
	}

	matches, _, _ := s.fetchMatchDetails(region, puuid, matchIds)
	return matches, nil
}

// NEW: UpdateSummoner Logic
func (s *SummonerService) UpdateSummoner(ctx context.Context, region, gameName, tagLine string) (*domain.Summoner, error) {
	// 1. Basic Info
	account, err := s.riotClient.GetAccountByRiotId(region, gameName, tagLine)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}

	// 2. Fetch Recent Matches (LIMIT 20 for MVP Update)
	// Theoretically we should fetch ALL since last update.
	// But let's start with 20.
	recentMatchIDs, err := s.riotClient.GetMatchIds(region, account.Puuid, 0, 20)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch match ids: %w", err)
	}

	// 3. Filter Existing
	// We check what we already have in DB to avoid re-fetching details
	// (Riot Rate Limits are precious)
	existingMap, err := s.matchRepo.GetExistingMatchIDs(ctx, recentMatchIDs)
	if err != nil {
		// Log error but proceed?
		fmt.Printf("Warning: DB check failed: %v\n", err)
		existingMap = make(map[string]bool)
	}

	var newMatchIDs []string
	for _, id := range recentMatchIDs {
		// Only fetch if NOT in DB
		if !existingMap[id] {
			newMatchIDs = append(newMatchIDs, id)
		}
	}

	// 4. Fetch Details
	matches, wins, err := s.fetchMatchDetails(region, account.Puuid, newMatchIDs)
	if err != nil {
		return nil, err
	}

	// 5. Save Matches to DB
	if len(matches) > 0 {
		go func() {
			saveCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := s.matchRepo.SaveBatch(saveCtx, matches); err != nil {
				fmt.Printf("Error saving matches: %v\n", err)
			}
		}()
	}

	// 6. Update Summoner in DB (LastUpdated)
	now := time.Now()

	// We need fresh summoner details (Level, Icon)
	summonerDetails, err := s.riotClient.GetSummonerByPuuid(region, account.Puuid)
	if err != nil {
		fmt.Printf("Warning: Failed to fetch summoner details for update: %v\n", err)
		return nil, err
	}

	totalMatches := len(matches)
	var winRate float64
	if totalMatches > 0 {
		winRate = float64(wins) / float64(totalMatches) * 100
	}

	score := 85.5
	gpi := domain.GPI{Versatility: 7.5, Consistency: 8.0, Aggression: 6.5, Vision: 4.0, Fighting: 7.0, Farming: 8.5, Survivability: 6.0, Objectives: 5.5}
	perfOverview := &domain.PerformanceOverview{
		Score: score, GoldDifferenceAt15: 1200, GoldShare: 0.24, DamageShare: 0.28, SoloDeaths: 2, SoloKills: 4, VisionScore: 15, MainRole: "JUNGLE", TotalMatchesAnalyzed: totalMatches,
	}

	summoner := &domain.Summoner{
		Puuid:               account.Puuid,
		GameName:            account.GameName,
		TagLine:             account.TagLine,
		Region:              region,
		ProfileIconId:       summonerDetails.ProfileIconId,
		SummonerLevel:       summonerDetails.SummonerLevel,
		LastUpdated:         &now,
		Score:               &score,
		RGGScore:            &domain.RGGScore{Score: score, GPI: gpi},
		WinRate:             &winRate,
		Matches:             matches,
		PerformanceOverview: perfOverview,
	}

	// Async Save Summoner
	go func(sum *domain.Summoner) {
		saveCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.summonerRepo.Save(saveCtx, sum); err != nil {
			fmt.Printf("Error saving summoner: %v\n", err)
		}
	}(summoner)

	return summoner, nil
}

// Helper to fetch details in parallel
func (s *SummonerService) fetchMatchDetails(region, puuid string, matchIds []string) ([]*domain.Match, int, error) {
	var matches []*domain.Match
	var wg sync.WaitGroup
	var mu sync.Mutex

	var wins int

	for _, matchId := range matchIds {
		wg.Add(1)
		go func(mid string) {
			defer wg.Done()
			matchDto, err := s.riotClient.GetMatch(region, mid)
			if err != nil {
				fmt.Printf("Error fetching match %s: %v\n", mid, err)
				return
			}

			// Find participant for this summoner
			var participant *riot.ParticipantDto
			for _, p := range matchDto.Info.Participants {
				if p.Puuid == puuid {
					participant = &p
					break
				}
			}

			if participant == nil {
				return
			}

			// Convert to Domain Match
			domainMatch := &domain.Match{
				Puuid:        puuid, // SET PUUID
				MatchId:      matchDto.Metadata.MatchId,
				ChampionName: participant.ChampionName,
				ChampionId:   participant.ChampionId,
				Kills:        participant.Kills,
				Deaths:       participant.Deaths,
				Assists:      participant.Assists,
				Win:          participant.Win,
				GameMode:     matchDto.Info.GameMode,
				GameCreation: float64(matchDto.Info.GameStartTimestamp),
			}

			mu.Lock()
			matches = append(matches, domainMatch)

			if participant.Win {
				wins++
			}
			mu.Unlock()

		}(matchId)
	}

	wg.Wait()
	return matches, wins, nil
}

func (s *SummonerService) SearchSummoners(ctx context.Context, query string) ([]*domain.Summoner, error) {
	return s.summonerRepo.Search(ctx, query)
}
