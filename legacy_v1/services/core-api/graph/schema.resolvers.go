package graph

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql/introspection"
	"github.com/redis/go-redis/v9"
	"github.com/tursucu/report.gg/pkg/analysis"
	"github.com/tursucu/report.gg/pkg/riot"
	"github.com/tursucu/report.gg/services/core-api/graph/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (r *queryResolver) AdminStats(ctx context.Context) (*model.AdminStats, error) {
	collection := r.DB.Collection("summoners")

	total, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	found, err := collection.CountDocuments(ctx, bson.M{"status": "FOUND"})
	if err != nil {
		return nil, err
	}

	notFound, err := collection.CountDocuments(ctx, bson.M{"status": "NOT_FOUND"})
	if err != nil {
		return nil, err
	}

	return &model.AdminStats{
		TotalSummoners:    int(total),
		FoundSummoners:    int(found),
		NotFoundSummoners: int(notFound),
	}, nil
}

func (r *queryResolver) RecentSearches(ctx context.Context, limit *int) ([]*model.Summoner, error) {
	l := 10
	if limit != nil {
		l = *limit
	}

	collection := r.DB.Collection("summoners")
	opts := options.Find().SetSort(bson.M{"lastUpdated": -1}).SetLimit(int64(l))

	cursor, err := collection.Find(ctx, bson.M{"lastUpdated": bson.M{"$exists": true}}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var rawResults []bson.M
	if err = cursor.All(ctx, &rawResults); err != nil {
		return nil, err
	}

	var results []*model.Summoner
	for _, raw := range rawResults {
		s := &model.Summoner{
			Puuid:    raw["puuid"].(string),
			GameName: raw["gameName"].(string),
			TagLine:  raw["tagLine"].(string),
			Region:   raw["region"].(string),
		}
		if val, ok := raw["profileIconId"]; ok {
			if i, ok := val.(int32); ok {
				v := int(i)
				s.ProfileIconID = &v
			}
			if i, ok := val.(int64); ok {
				v := int(i)
				s.ProfileIconID = &v
			}
		}
		if val, ok := raw["summonerLevel"]; ok {
			if i, ok := val.(int32); ok {
				v := int(i)
				s.SummonerLevel = &v
			}
			if i, ok := val.(int64); ok {
				v := int(i)
				s.SummonerLevel = &v
			}
		}
		if val, ok := raw["lastUpdated"]; ok {
			if t, ok := val.(interface{ String() string }); ok { // Primitive.DateTime?
				v := t.String()
				s.LastUpdated = &v
			} else if t, ok := val.(time.Time); ok {
				v := t.Format(time.RFC3339)
				s.LastUpdated = &v
			} else if t, ok := val.(interface{ Time() time.Time }); ok { // primitive.DateTime
				v := t.Time().Format(time.RFC3339)
				s.LastUpdated = &v
			}
		}
		if val, ok := raw["status"]; ok {
			if str, ok := val.(string); ok {
				s.Status = &str
			}
		}
		results = append(results, s)
	}

	return results, nil
}

func (r *queryResolver) GetAnalysis(ctx context.Context, region string, puuid string) (*model.RGGAnalysis, error) {
	// Fetch last 20 matches for analysis
	ids, err := r.RiotClient.GetMatchIdsByPuuid(puuid, 0, 20)
	if err != nil {
		return nil, err
	}

	var inputMatches []analysis.InputMatch
	type result struct {
		m   *analysis.InputMatch
		err error
	}
	ch := make(chan result, len(ids))

	for _, id := range ids {
		go func(mid string) {
			details, err := r.RiotClient.GetMatch(mid)
			if err != nil {
				ch <- result{err: err}
				return
			}

			// Map raw details to Analysis Input
			m := mapToAnalysis(details, puuid)
			if m == nil {
				ch <- result{}
				return
			}
			ch <- result{m: m}
		}(id)
	}

	for range ids {
		res := <-ch
		if res.m != nil {
			inputMatches = append(inputMatches, *res.m)
		}
	}

	// Analyze
	stats := analysis.Analyze(inputMatches)

	// Map to GraphQL Model
	categories := make([]*model.AnalysisCategory, len(stats.Categories))
	for i, c := range stats.Categories {
		categories[i] = &model.AnalysisCategory{
			Name:  c.Name,
			Score: c.Score,
			Grade: c.Grade,
			Tips:  c.Tips,
		}
	}

	return &model.RGGAnalysis{
		OverallScore: stats.OverallScore,
		RadarChart: &model.RadarData{
			Combat:     stats.Radar.Combat,
			Vision:     stats.Radar.Vision,
			Farming:    stats.Radar.Farming,
			Objectives: stats.Radar.Objectives,
			Survival:   stats.Radar.Survival,
		},
		Categories: categories,
	}, nil
}

func mapToAnalysis(data map[string]interface{}, puuid string) *analysis.InputMatch {
	info, _ := data["info"].(map[string]interface{})
	if info == nil {
		return nil
	}

	participants, _ := info["participants"].([]interface{})

	var myPart map[string]interface{}
	for _, p := range participants {
		pmap := p.(map[string]interface{})
		if pmap["puuid"] == puuid {
			myPart = pmap
			break
		}
	}

	if myPart == nil {
		return nil
	}

	return &analysis.InputMatch{
		Kills:       safeInt(myPart["kills"]),
		Deaths:      safeInt(myPart["deaths"]),
		Assists:     safeInt(myPart["assists"]),
		CS:          safeInt(myPart["totalMinionsKilled"]) + safeInt(myPart["neutralMinionsKilled"]),
		VisionScore: safeInt(myPart["visionScore"]),
		Damage:      safeInt(myPart["totalDamageDealtToChampions"]),
		Duration:    safeInt(info["gameDuration"]),
		Win:         safeBool(myPart["win"]),
	}
}

// This struct MUST be defined here or in another file in 'graph' package
type Resolver struct {
	DB         *mongo.Database
	Redis      *redis.Client
	RiotClient *riot.Client
}

// RefreshSummoner is the resolver for the refreshSummoner field.
func (r *mutationResolver) RefreshSummoner(ctx context.Context, region string, name string, tag string) (bool, error) {
	taskPayload := map[string]string{
		"region":       region,
		"summonerName": fmt.Sprintf("%s#%s", name, tag),
	}
	payloadBytes, _ := json.Marshal(taskPayload)
	r.Redis.RPush(ctx, "go_task_queue", payloadBytes)
	return true, nil
}

// GetSummoner is the resolver for the getSummoner field.
func (r *queryResolver) GetSummoner(ctx context.Context, region string, name string, tag string) (*model.SummonerProfile, error) {
	var result bson.M
	collection := r.DB.Collection("summoners")

	// Case insensitive regex search (and accent insensitive via collation)
	filter := bson.M{
		"region":   region,
		"gameName": name,
		"tagLine":  tag,
	}

	opts := options.FindOne().SetCollation(&options.Collation{Locale: "en", Strength: 1})
	err := collection.FindOne(ctx, filter, opts).Decode(&result)

	// If found in DB
	if err == nil {
		status, _ := result["status"].(string)
		if status == "" {
			status = "FOUND"
		}

		// Use stored data if found
		if status == "FOUND" {
			return &model.SummonerProfile{
				Status: model.SummonerStatusFound,
				Summoner: &model.Summoner{
					Puuid:         getString(result, "puuid"),
					GameName:      getString(result, "gameName"),
					TagLine:       getString(result, "tagLine"),
					ProfileIconID: getIntPtr(result, "profileIconId"),
					SummonerLevel: getIntPtr(result, "summonerLevel"),
					Region:        getString(result, "region"),
					LastUpdated:   strPtr(result["lastUpdated"]),
				},
			}, nil
		}

		// If NOT_FOUND was cached
		if status == model.SummonerStatusNotFound.String() {
			return &model.SummonerProfile{Status: model.SummonerStatusNotFound}, nil
		}

		// If PROCESSING was cached (should be rare now), treat as miss -> fetch again
	}

	// Not found in DB (or invalid status) -> Fetch from Riot API directly
	fmt.Printf("Fetching from Riot: %s#%s (%s)\n", name, tag, region)

	// 1. Get Account
	acc, err := r.RiotClient.GetAccountByRiotId(name, tag)
	if err != nil {
		log.Println("Riot Account API Error:", err)
		if strings.Contains(err.Error(), "404") {
			// Cache NOT_FOUND
			saveNotFound(ctx, collection, region, name, tag)
			return &model.SummonerProfile{Status: model.SummonerStatusNotFound}, nil
		}
		// Other error
		return nil, err
	}

	puuid := acc["puuid"].(string)

	// 2. Get Summoner
	sum, err := r.RiotClient.GetSummonerByPuuid(puuid)
	if err != nil {
		log.Println("Riot Summoner API Error:", err)
		return nil, err
	}

	// 3. Save to MongoDB (Sync)
	update := bson.M{
		"$set": bson.M{
			"puuid":         puuid,
			"gameName":      acc["gameName"],
			"tagLine":       acc["tagLine"],
			"profileIconId": sum["profileIconId"],
			"summonerLevel": sum["summonerLevel"],
			"region":        region,
			"status":        "FOUND",
			"lastUpdated":   time.Now(),
		},
	}
	// Upsert by PUUID to avoid duplicates
	upsertFilter := bson.M{"puuid": puuid}
	upsertOpts := options.Update().SetUpsert(true)
	_, err = collection.UpdateOne(ctx, upsertFilter, update, upsertOpts)
	if err != nil {
		log.Println("Mongo Save Error:", err)
	}

	// 4. Return Data
	return &model.SummonerProfile{
		Status: model.SummonerStatusFound,
		Summoner: &model.Summoner{
			Puuid:         puuid,
			GameName:      acc["gameName"].(string),
			TagLine:       acc["tagLine"].(string),
			ProfileIconID: intPtr(sum["profileIconId"]),
			SummonerLevel: intPtr(sum["summonerLevel"]),
			Region:        region,
			LastUpdated:   strPtr(time.Now()),
		},
	}, nil
}

func saveNotFound(ctx context.Context, col *mongo.Collection, region, name, tag string) {
	filter := bson.M{"region": region, "gameName": name, "tagLine": tag}
	update := bson.M{
		"$set": bson.M{
			"status":      "NOT_FOUND",
			"lastUpdated": time.Now(),
		},
	}
	// Collation for case insensitive matching of the key
	opts := options.Update().SetUpsert(true).SetCollation(&options.Collation{Locale: "en", Strength: 1})
	col.UpdateOne(ctx, filter, update, opts)
}

// SearchSummoner is the resolver for the searchSummoner field.
func (r *queryResolver) SearchSummoner(ctx context.Context, region string, query string) ([]*model.Summoner, error) {
	if len(query) < 1 {
		return []*model.Summoner{}, nil
	}

	collection := r.DB.Collection("summoners")

	// "Starts With" match (^query), case insensitive
	// Users expect results to start with what they typed.
	regexPattern := fmt.Sprintf("^%s", query)

	// Include records without status (old records) OR with status='FOUND'
	filter := bson.M{
		"region":   region,
		"gameName": bson.M{"$regex": regexPattern, "$options": "i"},
		"$or": []bson.M{
			{"status": bson.M{"$exists": false}},
			{"status": "FOUND"},
		},
	}

	// Limit to 10 results
	opts := options.Find().SetLimit(10)
	opts.SetSort(bson.M{"gameName": 1})

	// Sort by lastUpdated desc might be better but let's stick to simple first.
	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []*model.Summoner
	for cursor.Next(ctx) {
		var res bson.M
		if err := cursor.Decode(&res); err != nil {
			continue
		}
		results = append(results, &model.Summoner{
			Puuid:         getString(res, "puuid"),
			GameName:      getString(res, "gameName"),
			TagLine:       getString(res, "tagLine"),
			ProfileIconID: getIntPtr(res, "profileIconId"),
			SummonerLevel: getIntPtr(res, "summonerLevel"),
			Region:        getString(res, "region"),
			LastUpdated:   strPtr(res["lastUpdated"]),
		})
	}

	return results, nil
}

// Helpers for safe BSON extraction
func getString(m bson.M, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}
func getIntPtr(m bson.M, key string) *int {
	return intPtr(m[key])
}

// Mutation returns MutationResolver implementation.
func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }

// Helpers
func intPtr(v interface{}) *int {
	if v == nil {
		return nil
	}
	val, ok := v.(int32)
	if !ok {
		if f, ok := v.(float64); ok {
			i := int(f)
			return &i
		}
		if i, ok := v.(int64); ok {
			n := int(i)
			return &n
		}
		if i, ok := v.(int); ok {
			return &i
		}
		return nil
	}
	i := int(val)
	return &i
}

func strPtr(v interface{}) *string {
	if v == nil {
		return nil
	}
	if t, ok := v.(time.Time); ok {
		s := t.Format(time.RFC3339)
		return &s
	}
	s := fmt.Sprintf("%v", v)
	return &s
}

// [Methods]

// Introspection Resolvers

func (r *inputValueResolver) IsDeprecated(ctx context.Context, obj *introspection.InputValue) (bool, error) {
	return false, nil
}

func (r *inputValueResolver) DeprecationReason(ctx context.Context, obj *introspection.InputValue) (*string, error) {
	return nil, nil
}

// Helpers
func safeString(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func safeInt(v interface{}) int {
	if f, ok := v.(float64); ok {
		return int(f)
	}
	return 0
}

func safeBool(v interface{}) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	return false
}

// GetMatchHistory is the resolver for the getMatchHistory field.
func (r *queryResolver) GetMatchHistory(ctx context.Context, region string, puuid string, start *int, count *int) (*model.MatchHistory, error) {
	s := 0
	c := 20
	if start != nil {
		s = *start
	}
	if count != nil {
		c = *count
	}

	// 1. Get Match IDs
	ids, err := r.RiotClient.GetMatchIdsByPuuid(puuid, s, c)
	if err != nil {
		log.Println("Riot MatchIDs Error:", err)
		return nil, err
	}

	// 2. Fetch Details in Parallel
	var matches []*model.Match
	// Note: In production, limit concurrency to avoid hitting rate limits too hard or use worker pool.
	// For MVP with small count (20), we can spawn goroutines but might hit rate limits of Client.
	// Client handles wait, so it might be slow if we hit limits.

	type matchResult struct {
		m   *model.Match
		err error
	}
	ch := make(chan matchResult, len(ids))

	for _, id := range ids {
		go func(mid string) {
			details, err := r.RiotClient.GetMatch(mid)
			if err != nil {
				ch <- matchResult{err: err}
				return
			}
			m := mapMatch(details, puuid)
			ch <- matchResult{m: m}
		}(id)
	}

	for range ids {
		res := <-ch
		if res.m != nil {
			matches = append(matches, res.m)
		}
		// Log error but don't fail whole request?
		if res.err != nil {
			log.Println("Error fetching match detail:", res.err)
		}
	}

	return &model.MatchHistory{
		Matches: matches,
	}, nil
}

// Mapper helper
func mapMatch(data map[string]interface{}, puuid string) *model.Match {
	info, _ := data["info"].(map[string]interface{})
	if info == nil {
		return nil
	}

	participants, _ := info["participants"].([]interface{})

	// Extract my participant
	myPart := getMyParticipant(participants, puuid)
	if myPart == nil {
		return nil
	}

	gameCreation := int64(info["gameCreation"].(float64))

	// Map Participants for Detail View
	var mappedParticipants []*model.Participant
	for _, p := range participants {
		pmap := p.(map[string]interface{})
		mappedParticipants = append(mappedParticipants, mapParticipant(pmap))
	}

	// Map "My" Stats for Summary
	// NOTE: In the schema, Match fields are high-level summary.
	// They usually correspond to the requested player's stats.

	return &model.Match{
		MatchID:      data["metadata"].(map[string]interface{})["matchId"].(string),
		GameMode:     info["gameMode"].(string),
		GameCreation: time.UnixMilli(gameCreation).Format(time.RFC3339),
		GameDuration: safeInt(info["gameDuration"]),
		Victory:      safeBool(myPart["win"]),
		Champion: &model.ChampionInfo{
			ID:       safeInt(myPart["championId"]),
			Name:     myPart["championName"].(string),
			ImageURL: fmt.Sprintf("https://ddragon.leagueoflegends.com/cdn/14.2.1/img/champion/%s.png", myPart["championName"]),
		},
		Kda: &model.Kda{
			Kills:   safeInt(myPart["kills"]),
			Deaths:  safeInt(myPart["deaths"]),
			Assists: safeInt(myPart["assists"]),
			Ratio:   calculateKDA(safeInt(myPart["kills"]), safeInt(myPart["deaths"]), safeInt(myPart["assists"])),
		},
		Cs:          safeInt(myPart["totalMinionsKilled"]) + safeInt(myPart["neutralMinionsKilled"]),
		VisionScore: safeInt(myPart["visionScore"]),
		Damage:      safeInt(myPart["totalDamageDealtToChampions"]),

		Items:  mapItems(myPart),
		Spells: mapSpells(myPart),
		Runes:  mapRunes(myPart),

		Participants: mappedParticipants,
	}
}

// Helper to find my participant logic
func getMyParticipant(participants []interface{}, puuid string) map[string]interface{} {
	for _, p := range participants {
		pmap := p.(map[string]interface{})
		if pmap["puuid"] == puuid {
			return pmap
		}
	}
	return nil
}

func mapParticipant(p map[string]interface{}) *model.Participant {

	k := safeInt(p["kills"])
	d := safeInt(p["deaths"])
	a := safeInt(p["assists"])

	return &model.Participant{
		Puuid:    safeString(p["puuid"]),
		GameName: safeString(p["riotIdGameName"]),
		TagLine:  safeString(p["riotIdTagLine"]),
		Champion: &model.ChampionInfo{
			ID:       safeInt(p["championId"]),
			Name:     safeString(p["championName"]),
			ImageURL: fmt.Sprintf("https://ddragon.leagueoflegends.com/cdn/14.2.1/img/champion/%s.png", safeString(p["championName"])),
		},
		TeamID: safeInt(p["teamId"]),
		Win:    safeBool(p["win"]),
		Kda: &model.Kda{
			Kills:   k,
			Deaths:  d,
			Assists: a,
			Ratio:   calculateKDA(k, d, a),
		},
		Cs:                          safeInt(p["totalMinionsKilled"]) + safeInt(p["neutralMinionsKilled"]),
		VisionScore:                 safeInt(p["visionScore"]),
		TotalDamageDealtToChampions: safeInt(p["totalDamageDealtToChampions"]),
		Items:                       mapItems(p),
		Spells:                      mapSpells(p),
		Runes:                       mapRunes(p),
	}
}

func mapItems(p map[string]interface{}) []*model.Item {
	var items []*model.Item
	for i := 0; i <= 6; i++ {
		key := fmt.Sprintf("item%d", i)
		if val, ok := p[key]; ok {
			id := int(val.(float64))
			if id > 0 {
				items = append(items, &model.Item{
					ID:       id,
					Name:     fmt.Sprintf("Item %d", id), // Name requires another static data lookup, skip for MVP
					ImageURL: fmt.Sprintf("https://ddragon.leagueoflegends.com/cdn/14.2.1/img/item/%d.png", id),
				})
			}
		}
	}
	return items
}

var spellMap = map[int]string{
	1:  "SummonerBoost.png",
	3:  "SummonerExhaust.png",
	4:  "SummonerFlash.png",
	6:  "SummonerHaste.png",
	7:  "SummonerHeal.png",
	11: "SummonerSmite.png",
	12: "SummonerTeleport.png",
	13: "SummonerMana.png",
	14: "SummonerDot.png",
	21: "SummonerBarrier.png",
	32: "SummonerSnowball.png",
}

func mapSpells(p map[string]interface{}) []*model.Spell {
	var spells []*model.Spell
	for i := 1; i <= 2; i++ {
		key := fmt.Sprintf("summoner%dId", i)
		if val, ok := p[key]; ok {
			id := int(val.(float64))
			if id > 0 {
				img := spellMap[id]
				if img == "" {
					img = "SummonerFlash.png" // Default fallback
				}
				spells = append(spells, &model.Spell{
					ID:       id,
					Name:     fmt.Sprintf("Spell %d", id),
					ImageURL: fmt.Sprintf("https://ddragon.leagueoflegends.com/cdn/14.2.1/img/spell/%s", img),
				})
			}
		}
	}
	return spells
}

func mapRunes(p map[string]interface{}) []*model.Rune {
	// Perks are nested in p["perks"]["styles"]
	// Complex parsing, for MVP just return empty array or basic primary style
	return []*model.Rune{}
}

func calculateKDA(k, d, a int) float64 {
	if d == 0 {
		return float64(k + a)
	}
	return float64(k+a) / float64(d)
}

func (r *typeResolver) IsOneOf(ctx context.Context, obj *introspection.Type) (*bool, error) {
	b := false
	return &b, nil
}

func (r *Resolver) __InputValue() __InputValueResolver { return &inputValueResolver{r} }
func (r *Resolver) __Type() __TypeResolver             { return &typeResolver{r} }

type inputValueResolver struct{ *Resolver }
type typeResolver struct{ *Resolver }
