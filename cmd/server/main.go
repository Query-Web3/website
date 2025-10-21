package main

import (
	"log"
	"query-web3/internal/config"
	"query-web3/internal/database"
	"query-web3/internal/redis"
	"query-web3/internal/server"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database
	db, err := database.NewConnection(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize Redis cache service
	redisService, err := redis.NewRedisService(&cfg.Redis)
	if err != nil {
		log.Printf("Warning: Failed to initialize Redis: %v", err)
		log.Println("Continuing without Redis cache...")
		redisService = nil
	}

	var cacheService *redis.CacheService
	if redisService != nil {
		cacheService = redis.NewCacheService(redisService)
		log.Println("Redis cache service initialized successfully")
	}

	// Create server
	srv := server.NewServer(cfg, db, cacheService)

	// Start server
	log.Printf("Starting server on port %s", cfg.Server.Port)
	if err := srv.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
