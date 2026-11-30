package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/sebeta/betiny-url/internal/config"
	"github.com/sebeta/betiny-url/internal/server"
	"github.com/sebeta/betiny-url/internal/store"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Printf("⚠️  warning: could not load .env file: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("💥 failed to load config: %v", err)
	}

	pool, err := store.NewDatabasePool(cfg.DatabaseDSN())
	if err != nil {
		log.Fatalf("💥 failed to connect to database: %v", err)
	}
	defer pool.Close()
	log.Println("✅ Connected to database")

	redisClient, err := store.NewRedisClient(cfg.RedisAddress())
	if err != nil {
		log.Fatalf("💥 failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()
	log.Println("✅ Connected to Redis")

	srv := server.New(pool, redisClient, cfg.BaseURL)

	httpServer := &http.Server{
		Addr:              ":8080",
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("🚀 Betiny URL API starting on :8080")
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatalf("💥 server error: %v", err)
	}
}
