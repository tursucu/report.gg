package storage

import (
	"context"

	"github.com/tursucu/report.gg/apps/core-api/internal/core/domain"
	"github.com/tursucu/report.gg/apps/core-api/internal/core/ports"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoSummonerRepository struct {
	collection *mongo.Collection
}

func NewMongoSummonerRepository(db *mongo.Database) ports.SummonerRepository {
	return &MongoSummonerRepository{
		collection: db.Collection("summoners"),
	}
}

func (r *MongoSummonerRepository) Save(ctx context.Context, summoner *domain.Summoner) error {
	filter := bson.M{"puuid": summoner.Puuid}
	update := bson.M{"$set": summoner}
	opts := options.Update().SetUpsert(true)
	_, err := r.collection.UpdateOne(ctx, filter, update, opts)
	return err
}

func (r *MongoSummonerRepository) FindByPuuid(ctx context.Context, puuid string) (*domain.Summoner, error) {
	var summoner domain.Summoner
	err := r.collection.FindOne(ctx, bson.M{"puuid": puuid}).Decode(&summoner)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	// MongoDB stores time in UTC, Decode handles it.
	return &summoner, nil
}

func (r *MongoSummonerRepository) FindByRiotID(ctx context.Context, name, tag string) (*domain.Summoner, error) {
	// Simple implementation
	var summoner domain.Summoner
	err := r.collection.FindOne(ctx, bson.M{"gameName": name, "tagLine": tag}).Decode(&summoner)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &summoner, nil
}

func (r *MongoSummonerRepository) Search(ctx context.Context, query string) ([]*domain.Summoner, error) {
	// Regex search on gameName
	// Case insensitive
	filter := bson.M{
		"gameName": bson.M{
			"$regex":   query,
			"$options": "i",
		},
	}
	// Limit to 10 results
	opts := options.Find().SetLimit(10)

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var summoners []*domain.Summoner
	if err := cursor.All(ctx, &summoners); err != nil {
		return nil, err
	}
	return summoners, nil
}
