package graph

import (
	"github.com/tursucu/report.gg/apps/core-api/graph/model"
	"github.com/tursucu/report.gg/apps/core-api/internal/core/domain"
)

func mapDomainSummonerToGraphQL(s *domain.Summoner) *model.Summoner {
	if s == nil {
		return nil
	}

	matches := make([]*model.Match, len(s.Matches))
	for i, m := range s.Matches {
		matches[i] = &model.Match{
			MatchID:      m.MatchId,
			ChampionName: m.ChampionName,
			ChampionID:   m.ChampionId,
			Kills:        m.Kills,
			Deaths:       m.Deaths,
			Assists:      m.Assists,
			Win:          m.Win,
			GameMode:     m.GameMode,
			GameCreation: m.GameCreation,
		}
	}

	var rggScore *model.RGGScore
	if s.RGGScore != nil {
		rggScore = &model.RGGScore{
			Score: s.RGGScore.Score,
			Gpi: &model.Gpi{
				Versatility:   s.RGGScore.GPI.Versatility,
				Consistency:   s.RGGScore.GPI.Consistency,
				Aggression:    s.RGGScore.GPI.Aggression,
				Vision:        s.RGGScore.GPI.Vision,
				Fighting:      s.RGGScore.GPI.Fighting,
				Farming:       s.RGGScore.GPI.Farming,
				Survivability: s.RGGScore.GPI.Survivability,
				Objectives:    s.RGGScore.GPI.Objectives,
			},
		}
	}

	var perfOverview *model.PerformanceOverview
	if s.PerformanceOverview != nil {
		perfOverview = &model.PerformanceOverview{
			Score:                s.PerformanceOverview.Score,
			GoldDifferenceAt15:   s.PerformanceOverview.GoldDifferenceAt15,
			GoldShare:            s.PerformanceOverview.GoldShare,
			DamageShare:          s.PerformanceOverview.DamageShare,
			SoloDeaths:           s.PerformanceOverview.SoloDeaths,
			SoloKills:            s.PerformanceOverview.SoloKills,
			VisionScore:          s.PerformanceOverview.VisionScore,
			MainRole:             s.PerformanceOverview.MainRole,
			TotalMatchesAnalyzed: s.PerformanceOverview.TotalMatchesAnalyzed,
		}
	}

	var lastUpdatedStr *string
	if s.LastUpdated != nil {
		str := s.LastUpdated.Format("2006-01-02T15:04:05Z07:00")
		lastUpdatedStr = &str
	}

	return &model.Summoner{
		Puuid:               s.Puuid,
		GameName:            s.GameName,
		TagLine:             s.TagLine,
		Region:              s.Region,
		ProfileIconID:       s.ProfileIconId,
		SummonerLevel:       s.SummonerLevel,
		LastUpdated:         lastUpdatedStr,
		Score:               s.Score,
		RggScore:            rggScore,
		WinRate:             s.WinRate,
		Matches:             matches,
		PerformanceOverview: perfOverview,
	}
}
