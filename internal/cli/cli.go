package cli

import (
	"fmt"
	"log"
	"query-web3/internal/config"
	"query-web3/internal/database"
	"query-web3/internal/redis"
	"query-web3/internal/server"

	"github.com/spf13/cobra"
)

// NewServerCommand creates server command
func NewServerCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "server",
		Short: "Start QueryWeb3 API server",
		Long:  `Start QueryWeb3 API server to provide Web3 data analysis services`,
		Run: func(cmd *cobra.Command, args []string) {
			// Load configuration
			cfg, err := config.Load()
			if err != nil {
				log.Fatalf("Failed to load config: %v", err)
			}

			// Initialize database connection
			db, err := database.NewConnection(cfg)
			if err != nil {
				log.Fatalf("Failed to connect to database: %v", err)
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

			// Create server instance
			srv := server.NewServer(cfg, db, cacheService)

			// Start server
			log.Printf("Starting server on :%s", cfg.Server.Port)
			if err := srv.Start(); err != nil {
				log.Fatalf("Failed to start server: %v", err)
			}
		},
	}
}

// NewMigrateCommand creates database migration command
func NewMigrateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "migrate",
		Short: "Execute database migration",
		Long:  `Execute database migration to create or update database table structures`,
		Run: func(cmd *cobra.Command, args []string) {
			// Load configuration
			cfg, err := config.Load()
			if err != nil {
				log.Fatalf("Failed to load config: %v", err)
			}

			// Initialize database connection (automatically executes migration)
			_, err = database.NewConnection(cfg)
			if err != nil {
				log.Fatalf("Failed to connect to database: %v", err)
			}

			log.Println("Database migration completed successfully")
		},
	}
}

// NewVersionCommand creates version command
func NewVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show version information",
		Long:  `Show QueryWeb3 version information`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("QueryWeb3 v1.0.0")
			fmt.Println("Web3 Data Analysis Platform")
		},
	}
}
