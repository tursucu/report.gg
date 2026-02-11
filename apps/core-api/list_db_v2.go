package main

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		panic(err)
	}
	defer client.Disconnect(ctx)

	coll := client.Database("reportgg_v2").Collection("summoners")

	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		panic(err)
	}

	var results []bson.M
	if err = cursor.All(ctx, &results); err != nil {
		panic(err)
	}

	fmt.Println("Count:", len(results))
	for _, doc := range results {
		fmt.Printf("- Name: '%v', Region: '%v' (Type: %T)\n", doc["gameName"], doc["region"], doc["region"])
	}
}
