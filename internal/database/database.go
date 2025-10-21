package database

import (
	"fmt"
	"query-web3/internal/config"
	"query-web3/internal/models"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewConnection creates a new database connection with connection pool
func NewConnection(cfg *config.Config) (*gorm.DB, error) {
	dsn := cfg.Database.GetDSN()

	// Configure database connection with connection pool
	sqlDB, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn), // Reduce log noise
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Get underlying sql.DB to configure connection pool
	db, err := sqlDB.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	// Configure connection pool for better performance
	db.SetMaxIdleConns(10)                  // Maximum idle connections
	db.SetMaxOpenConns(100)                 // Maximum open connections
	db.SetConnMaxLifetime(time.Hour)        // Maximum connection lifetime
	db.SetConnMaxIdleTime(30 * time.Minute) // Maximum idle time

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Auto migrate database tables
	if err := sqlDB.AutoMigrate(
		&models.Chain{},
		&models.AssetType{},
		&models.ReturnType{},
		&models.Token{},
		&models.TokenDailyStat{},
		&models.YieldStat{},
		&models.StatCycle{},
	); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return sqlDB, nil
}

// CloseConnection closes database connection
func CloseConnection(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
