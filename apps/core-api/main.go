package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
	"github.com/tursucu/report.gg/apps/core-api/graph"
	"github.com/tursucu/report.gg/apps/core-api/internal/adapters/handlers"
	"github.com/tursucu/report.gg/apps/core-api/internal/adapters/riot"
	"github.com/tursucu/report.gg/apps/core-api/internal/adapters/storage"
	"github.com/tursucu/report.gg/apps/core-api/internal/core/services"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const defaultPort = "4000"

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	// 1. Database Connection
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	db := client.Database("reportgg_v2")

	// 1.5 Redis Connection
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisClient, err := storage.NewRedisClient(redisAddr)
	if err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v", err)
	} else {
		log.Println("Connected to Redis successfully")
	}

	// 2. Repositories
	userRepo := storage.NewMongoUserRepository(db)

	// 3. Services
	userService := services.NewUserService(userRepo)

	// 4. Middleware
	authMiddleware := handlers.NewAuthMiddleware(userService)

	// 5. RSO Adapter (Keep existing)
	riotAdapter := riot.NewRiotAdapter(redisClient)

	// 5.5 Riot API Client & Summoner Service
	riotApiKey := os.Getenv("RIOT_API_KEY")
	riotClient := riot.NewClient(riotApiKey)

	matchRepo := storage.NewMongoMatchRepository(db)
	summonerRepo := storage.NewMongoSummonerRepository(db)
	summonerService := services.NewSummonerService(riotClient, matchRepo, summonerRepo)

	// 6. GraphQL Server
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{
		UserService:     userService,
		RiotAdapter:     riotAdapter,
		SummonerService: summonerService,
	}}))

	// 6. CORS & HTTP Handler
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:3001"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	})

	mux := http.NewServeMux()
	mux.Handle("/", playground.Handler("GraphQL playground", "/query"))
	mux.Handle("/query", authMiddleware.Middleware(srv))

	log.Printf("connect to http://localhost:%s/ for GraphQL playground", port)
	log.Fatal(http.ListenAndServe(":"+port, c.Handler(mux)))
}
