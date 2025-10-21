package server

import (
	"query-web3/internal/config"
	"query-web3/internal/handlers"
	"query-web3/internal/redis"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"gorm.io/gorm"
)

type Server struct {
	app   *fiber.App
	db    *gorm.DB
	cfg   *config.Config
	cache *redis.CacheService
}

// NewServer creates a new server instance
func NewServer(cfg *config.Config, db *gorm.DB, cache *redis.CacheService) *Server {
	app := fiber.New(fiber.Config{
		AppName: "QueryWeb3 API",
	})

	// Configure CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Join(cfg.CORS.AllowedOrigins, ","),
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true,
	}))

	server := &Server{
		app:   app,
		db:    db,
		cfg:   cfg,
		cache: cache,
	}

	server.setupRoutes()

	return server
}

// setupRoutes sets up routes
func (s *Server) setupRoutes() {
	// Create handler with cache service
	handler := handlers.NewHandler(s.db, s.cache)

	// API v1 route group
	api := s.app.Group("/api/v1")

	// Volume and transaction statistics routes
	volTxns := api.Group("/vol-txns")
	volTxns.Post("/", handler.GetVolTxns)

	// Yield statistics routes
	yield := api.Group("/yield")
	yield.Post("/", handler.GetYield)

	// Metadata routes
	api.Get("/chains", handler.GetChains)
	api.Get("/cycles", handler.GetCycles)
	api.Get("/asset-types", handler.GetAssetTypes)
	api.Get("/return-types", handler.GetReturnTypes)
	api.Get("/tokens", handler.GetTokens)

	// Root route
	s.app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Welcome to QueryWeb3 API",
		})
	})
}

// Start starts the server
func (s *Server) Start() error {
	return s.app.Listen(":" + s.cfg.Server.Port)
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() error {
	// Close cache connection
	if s.cache != nil {
		s.cache.Close()
	}
	return s.app.Shutdown()
}
