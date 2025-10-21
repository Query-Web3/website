package models

import (
	"time"
)

// Chain represents blockchain network
type Chain struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:50;not null" json:"name"`
	ChainID   int       `gorm:"not null;unique" json:"chain_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// AssetType represents asset type
type AssetType struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:50;not null;unique" json:"name"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// ReturnType represents return type
type ReturnType struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:50;not null;unique" json:"name"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// Token represents token
type Token struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ChainID     int       `gorm:"not null" json:"chain_id"`
	Address     string    `gorm:"size:42;not null" json:"address"`
	Symbol      string    `gorm:"size:20;not null" json:"symbol"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Decimals    int       `gorm:"not null" json:"decimals"`
	AssetTypeID int       `gorm:"not null" json:"asset_type_id"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TokenDailyStat represents token daily statistics
type TokenDailyStat struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TokenID   int       `gorm:"not null" json:"token_id"`
	Date      time.Time `gorm:"type:date;not null" json:"date"`
	Volume    float64   `gorm:"type:decimal(36,18);not null" json:"volume"`
	VolumeUSD float64   `gorm:"type:decimal(36,18);not null" json:"volume_usd"`
	TxnsCount int       `gorm:"not null" json:"txns_count"`
	PriceUSD  float64   `gorm:"type:decimal(36,18);not null" json:"price_usd"`
	VolumeYoY *float64  `gorm:"type:decimal(10,2)" json:"volume_yoy"`
	VolumeQoQ *float64  `gorm:"type:decimal(10,2)" json:"volume_qoq"`
	TxnsYoY   *float64  `gorm:"type:decimal(10,2)" json:"txns_yoy"`
	TxnsQoQ   *float64  `gorm:"type:decimal(10,2)" json:"txns_qoq"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// YieldStat represents yield statistics
type YieldStat struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	TokenID      int       `gorm:"not null" json:"token_id"`
	ReturnTypeID int       `gorm:"not null" json:"return_type_id"`
	PoolAddress  string    `gorm:"size:42;not null" json:"pool_address"`
	Date         time.Time `gorm:"type:date;not null" json:"date"`
	APY          float64   `gorm:"type:decimal(10,2);not null" json:"apy"`
	TVL          float64   `gorm:"type:decimal(36,18);not null" json:"tvl"`
	TVLUSD       float64   `gorm:"type:decimal(36,18);not null" json:"tvl_usd"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// StatCycle represents statistics cycle
type StatCycle struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:20;not null;unique" json:"name"`
	Days      int       `gorm:"not null" json:"days"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName sets table name
func (Chain) TableName() string {
	return "dim_chains"
}

func (AssetType) TableName() string {
	return "dim_asset_types"
}

func (ReturnType) TableName() string {
	return "dim_return_types"
}

func (Token) TableName() string {
	return "dim_tokens"
}

func (TokenDailyStat) TableName() string {
	return "fact_token_daily_stats"
}

func (YieldStat) TableName() string {
	return "fact_yield_stats"
}

func (StatCycle) TableName() string {
	return "dim_stat_cycles"
}
