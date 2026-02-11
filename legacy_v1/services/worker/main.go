package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/tursucu/report.gg/pkg/riot"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Task structure from Node.js BullMQ
type JobData struct {
	Region       string `json:"region"`
	SummonerName string `json:"summonerName"`
}

// BullMQ wraps data in a specific JSON structure, but if we are rewriting,
// we can simplify to raw JSON or match BullMQ format.
// For MVP, let's assume we are reading raw JSON from a Redis List "riot-api-tasks"
// Or we can use `hibiken/asynq` for a robust queue.
// Let's stick to simple Redis RPOP for now to demonstrate logic.

func main() {
	redisAddr := os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT")
	mongoURI := os.Getenv("MONGO_URI")
	apiKey := os.Getenv("RIOT_API_KEY")

	// Dependencies
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	riotClient := riot.NewClient(apiKey, "euw1", redisAddr)

	ctx := context.TODO()
	mongoClient, _ := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	db := mongoClient.Database("reportgg")
	summColl := db.Collection("summoners")

	fmt.Println("Go Worker Started...")

	for {
		// Blocking Pop from Queue
		// Note: BullMQ uses specific key structures.
		// If we use Asynq or similar in Go, it's easier.
		// For this MVP transition, we will listen to a simple list `go_queue`
		// and update the Core API to push there.
		val, err := rdb.BLPop(ctx, 0*time.Second, "go_task_queue").Result()
		if err != nil {
			log.Println("Redis error:", err)
			time.Sleep(1 * time.Second)
			continue
		}

		// val[1] is the payload
		var job JobData
		if err := json.Unmarshal([]byte(val[1]), &job); err != nil {
			log.Println("Invalid job:", val[1])
			continue
		}

		processJob(ctx, job, riotClient, summColl)
	}
}

func processJob(ctx context.Context, job JobData, api *riot.Client, col *mongo.Collection) {
	fmt.Printf("Processing %s for %s\n", job.SummonerName, job.Region)

	parts := strings.Split(job.SummonerName, "#")
	if len(parts) < 2 {
		return
	}
	gameName, tagLine := parts[0], parts[1]

	// Helper to update by Name+Tag (used for 404s or initial link)
	updateByNameTag := func(status string) {
		filter := bson.M{
			"region":   job.Region,
			"gameName": gameName,
			"tagLine":  tagLine,
		}
		// Collation needed to match the record inserted by resolver (which might be case insensitive matched??)
		// Actually resolver inserted EXACTLY what user sent.
		// So simple match should work IF user sent same casing.
		// But let's use Collation just in case.
		opts := options.Update().SetCollation(&options.Collation{Locale: "en", Strength: 1})

		update := bson.M{
			"$set": bson.M{
				"status":      status,
				"lastUpdated": time.Now(),
			},
		}
		col.UpdateOne(ctx, filter, update, opts)
	}

	// 1. Get Account
	acc, err := api.GetAccountByRiotId(gameName, tagLine)
	if err != nil {
		log.Println("Riot Account API Error:", err)
		if strings.Contains(err.Error(), "404") {
			// Save NOT_FOUND
			updateByNameTag("NOT_FOUND")
			fmt.Println("❌ Summoner not found:", gameName)
		}
		return
	}
	puuid := acc["puuid"].(string)

	// 2. Get Summoner
	sum, err := api.GetSummonerByPuuid(puuid)
	if err != nil {
		log.Println("Riot Summoner API Error:", err)
		return
	}

	// 3. Save to MongoDB (FOUND)
	// We want to update the "PROCESSING" record if it exists (by Name+Tag OR by PUUID).
	// But duplicate records might exist if user searched different casing.
	// Best to Upsert by PUUID (Source of Truth), and maybe delete the "PROCESSING" placeholder if it has no PUUID?
	// Or just update the By-Name record to have PUUID.

	// Strategy: Try to update by Name+Tag first to "claim" the processing record.
	// Then set PUUID.

	filter := bson.M{
		"region":   job.Region,
		"gameName": gameName,
		"tagLine":  tagLine,
	}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetCollation(&options.Collation{Locale: "en", Strength: 1})

	update := bson.M{
		"$set": bson.M{
			"puuid":         puuid,
			"gameName":      acc["gameName"],
			"tagLine":       acc["tagLine"],
			"profileIconId": sum["profileIconId"],
			"summonerLevel": sum["summonerLevel"],
			"region":        job.Region,
			"status":        "FOUND",
			"lastUpdated":   time.Now(),
		},
	}
	col.FindOneAndUpdate(ctx, filter, update, opts)

	fmt.Println("✅ Saved summoner:", gameName)
}
