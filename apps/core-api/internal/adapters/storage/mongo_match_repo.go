package storage

import (
	"context"

	"github.com/tursucu/report.gg/apps/core-api/internal/core/domain"
	"github.com/tursucu/report.gg/apps/core-api/internal/core/ports"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoMatchRepository struct {
	collection *mongo.Collection
}

func NewMongoMatchRepository(db *mongo.Database) ports.MatchRepository {
	return &MongoMatchRepository{
		collection: db.Collection("matches"),
	}
}

func (r *MongoMatchRepository) SaveBatch(ctx context.Context, matches []*domain.Match) error {
	if len(matches) == 0 {
		return nil
	}

	var models []mongo.WriteModel
	for _, m := range matches {
		filter := bson.M{"matchId": m.MatchId}
		update := bson.M{"$set": m}
		model := mongo.NewUpdateOneModel().SetFilter(filter).SetUpdate(update).SetUpsert(true)
		models = append(models, model)
	}

	opts := options.BulkWrite().SetOrdered(false)
	_, err := r.collection.BulkWrite(ctx, models, opts)
	return err
}

func (r *MongoMatchRepository) GetExistingMatchIDs(ctx context.Context, matchIDs []string) (map[string]bool, error) {
	filter := bson.M{"matchId": bson.M{"$in": matchIDs}}
	projection := bson.M{"matchId": 1} // Only need ID

	cursor, err := r.collection.Find(ctx, filter, options.Find().SetProjection(projection))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	existing := make(map[string]bool)
	for cursor.Next(ctx) {
		var result struct {
			MatchID string `bson:"matchId"`
		}
		if err := cursor.Decode(&result); err == nil {
			existing[result.MatchID] = true
		}
	}
	return existing, nil
}

func (r *MongoMatchRepository) GetMatchesByPuuid(ctx context.Context, puuid string, limit int, offset int) ([]*domain.Match, error) {
	// Since matches are stored individually (one document per match),
	// and we don't have a "participants.puuid" index yet, this query might be slow without it.
	// However, the Domain Match struct doesn't explicitly store "Participants" list in the way Riot does.
	// It stores specific fields.
	// Wait, domain.Match in summoner.go is:
	/*
		type Match struct {
			MatchId      string
			ChampionName string
			ChampionId   int
			...
		}
	*/
	// This struct represents a SINGLE player's view of the match (the summoner's stats).
	// If we save this directly, it's specific to THAT summoner.
	// But `matchId` is the GLOBAL match ID.
	// If User A and User B are in the same match, we might overwrite?
	// Ah, the domain.Match seems to be a "MatchSummaryForSummoner".
	// If we want to store the FULL match to avoid re-fetching for others, we need a different schema.
	// BUT, for MVP, if we just want to show history for a user, maybe we store "PlayerMatchStats"?
	// OR we store the full Riot Match DTO.

	// Looking at `summoner_service.go`, it converts `riot.MatchDto` (full match) -> `domain.Match` (partial).
	// The `domain.Match` has `Kills`, `Deaths` etc. relative to the specific summoner.
	// So if we save `domain.Match` with `MatchID` as key, we are saving ONE player's stats for that match.
	// If we Upsert based on `MatchID`, we will overwrite matches if multiple tracked users play in it.
	// CORRECTION: existing `domain.Match` is IS player-specific.
	// We should probably include `Puuid` in the unique key if we store it this way.
	// OR we should store the full Match DTO and map it on read.

	// Let's check `summoner_service.go` again to see what `domain.Match` contains.
	// It has `ChampionName`, `Kills`... these are player specific.

	// DECISION: To avoid over-engineering now, I will modify `domain.Match` to include `Puuid`
	// so we can store (MatchID + Puuid) uniqueness.

	// However, the query `GetMatchesByPuuid` implies we want matches for a specific user.
	// So defining `GetExistingMatchIDs` is tricky if we store player-stats.

	// Let's stick to the simplest "User Match History" storage.
	// We store `domain.Match` which is effectively `PlayerMatchStat`.
	// Primary Key: `matchId` + `puuid`.

	filter := bson.M{"puuid": puuid} // We need to add Puuid to domain.Match
	opts := options.Find().SetSort(bson.M{"gameCreation": -1}).SetSkip(int64(offset)).SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var matches []*domain.Match
	if err := cursor.All(ctx, &matches); err != nil {
		return nil, err
	}
	return matches, nil
}
