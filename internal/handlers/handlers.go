package handlers

import (
	"query-web3/internal/models"
	"query-web3/internal/redis"
	"query-web3/internal/schemas"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Handler struct {
	db    *gorm.DB
	cache *redis.CacheService
}

// NewHandler creates a new handler
func NewHandler(db *gorm.DB, cache *redis.CacheService) *Handler {
	return &Handler{db: db, cache: cache}
}

// GetVolTxns gets volume and transaction statistics
func (h *Handler) GetVolTxns(c *fiber.Ctx) error {
	var query schemas.VolTxnsQuery
	if err := c.BodyParser(&query); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate date range
	if query.FromDate.After(query.ToDate) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid date range: from_date must be earlier than or equal to to_date",
		})
	}

	// Get statistics cycle
	var statCycle models.StatCycle
	if err := h.db.Where("name = ?", query.Cycle).First(&statCycle).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Invalid cycle",
		})
	}

	// Build base query with optimized joins and indexing hints
	queryBuilder := h.db.Table("fact_token_daily_stats").
		Select(`
			fact_token_daily_stats.*,
			dim_tokens.symbol as token_symbol,
			dim_chains.name as chain_name
		`).
		Joins("JOIN dim_tokens ON dim_tokens.id = fact_token_daily_stats.token_id").
		Joins("JOIN dim_chains ON dim_chains.id = dim_tokens.chain_id").
		Where("fact_token_daily_stats.date BETWEEN ? AND ?", query.FromDate, query.ToDate)

	// If chain is specified, add chain filter
	if query.Chain != "" {
		var chain models.Chain
		if err := h.db.Where("name = ?", query.Chain).First(&chain).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Chain not found",
			})
		}
		queryBuilder = queryBuilder.Where("dim_tokens.chain_id = ?", chain.ID)
	}

	// Execute query, order by volume descending
	var results []struct {
		models.TokenDailyStat
		TokenSymbol string `gorm:"column:token_symbol"`
		ChainName   string `gorm:"column:chain_name"`
	}

	if err := queryBuilder.Order("fact_token_daily_stats.volume DESC").Find(&results).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to query database",
		})
	}

	// Build response data
	responseData := make([]schemas.VolTxnsResponse, 0, len(results))
	for _, result := range results {
		responseData = append(responseData, schemas.VolTxnsResponse{
			Time:    result.Date,
			Volume:  result.Volume,
			YoY:     result.VolumeYoY,
			QoQ:     result.VolumeQoQ,
			Txns:    result.TxnsCount,
			TxnsYoY: result.TxnsYoY,
			TxnsQoQ: result.TxnsQoQ,
			Token:   &result.TokenSymbol,
			Chain:   &result.ChainName,
		})
	}

	response := schemas.VolTxnsListResponse{
		Data:  responseData,
		Total: len(responseData),
	}

	return c.JSON(response)
}

// GetYield gets yield statistics
func (h *Handler) GetYield(c *fiber.Ctx) error {
	var query schemas.YieldQuery
	if err := c.BodyParser(&query); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Build base query
	queryBuilder := h.db.Table("fact_yield_stats").
		Select(`
			fact_yield_stats.*,
			dim_tokens.symbol as token_symbol,
			fact_token_daily_stats.price_usd,
			dim_chains.name as chain_name,
			dim_return_types.name as return_type_name,
			dim_asset_types.name as asset_type_name
		`).
		Joins("JOIN dim_tokens ON dim_tokens.id = fact_yield_stats.token_id").
		Joins("JOIN fact_token_daily_stats ON fact_token_daily_stats.token_id = dim_tokens.id AND fact_token_daily_stats.date = ?", query.Date).
		Joins("JOIN dim_chains ON dim_chains.id = dim_tokens.chain_id").
		Joins("JOIN dim_return_types ON dim_return_types.id = fact_yield_stats.return_type_id").
		Joins("JOIN dim_asset_types ON dim_asset_types.id = dim_tokens.asset_type_id").
		Where("fact_yield_stats.date = ?", query.Date)

	// Build filter conditions
	if query.Chain != nil && *query.Chain != "" {
		var chain models.Chain
		if err := h.db.Where("name = ?", *query.Chain).First(&chain).Error; err == nil {
			queryBuilder = queryBuilder.Where("dim_chains.id = ?", chain.ID)
		}
	}

	if query.AssetType != nil && *query.AssetType != "" {
		var assetType models.AssetType
		if err := h.db.Where("name = ?", *query.AssetType).First(&assetType).Error; err == nil {
			queryBuilder = queryBuilder.Where("dim_tokens.asset_type_id = ?", assetType.ID)
		}
	}

	if query.ReturnType != nil && *query.ReturnType != "" {
		var returnType models.ReturnType
		if err := h.db.Where("name = ?", *query.ReturnType).First(&returnType).Error; err == nil {
			queryBuilder = queryBuilder.Where("fact_yield_stats.return_type_id = ?", returnType.ID)
		}
	}

	if query.Token != nil && *query.Token != "" {
		queryBuilder = queryBuilder.Where("dim_tokens.symbol = ?", *query.Token)
	}

	// Calculate total records
	var totalRecords int64
	if err := queryBuilder.Count(&totalRecords).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to count records",
		})
	}

	// Calculate pagination info
	totalPages := (int(totalRecords) + query.PageSize - 1) / query.PageSize
	offset := (query.Page - 1) * query.PageSize

	// Execute paginated query, order by APY descending
	var results []struct {
		models.YieldStat
		TokenSymbol    string  `gorm:"column:token_symbol"`
		PriceUSD       float64 `gorm:"column:price_usd"`
		ChainName      string  `gorm:"column:chain_name"`
		ReturnTypeName string  `gorm:"column:return_type_name"`
		AssetTypeName  string  `gorm:"column:asset_type_name"`
	}

	if err := queryBuilder.Order("fact_yield_stats.apy DESC").
		Offset(offset).
		Limit(query.PageSize).
		Find(&results).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to query database",
		})
	}

	// Build response data
	responseData := make([]schemas.YieldResponse, 0, len(results))
	for _, result := range results {
		// Get yesterday's data
		var yesterdayStat struct {
			VolumeUSD float64 `gorm:"column:volume_usd"`
			TxnsCount int     `gorm:"column:txns_count"`
		}

		yesterday := query.Date.AddDate(0, 0, -1)
		h.db.Table("fact_token_daily_stats").
			Select("volume_usd, txns_count").
			Where("token_id = ? AND date = ?", result.TokenID, yesterday).
			First(&yesterdayStat)

		responseData = append(responseData, schemas.YieldResponse{
			Token:      result.TokenSymbol,
			APY:        result.APY,
			TVLUSD:     result.TVLUSD,
			PriceUSD:   result.PriceUSD,
			Chain:      result.ChainName,
			ReturnType: result.ReturnTypeName,
			Vol24HUSD:  yesterdayStat.VolumeUSD,
			Txns24H:    yesterdayStat.TxnsCount,
			AssetType:  result.AssetTypeName,
			Date:       result.Date,
		})
	}

	response := schemas.YieldListResponse{
		PaginatedResponse: schemas.PaginatedResponse{
			Total:      int(totalRecords),
			Page:       query.Page,
			PageSize:   query.PageSize,
			TotalPages: totalPages,
			HasNext:    query.Page < totalPages,
			HasPrev:    query.Page > 1,
		},
		Data: responseData,
	}

	return c.JSON(response)
}

// GetChains gets all blockchain networks with Redis caching
func (h *Handler) GetChains(c *fiber.Ctx) error {
	var chainNames []string

	// Use cache with 1 hour expiration for metadata
	err := h.cache.GetMetadata(redis.CacheKeyChains, &chainNames, func() (interface{}, error) {
		var chains []models.Chain
		if err := h.db.Find(&chains).Error; err != nil {
			return nil, err
		}

		names := make([]string, len(chains))
		for i, chain := range chains {
			names[i] = chain.Name
		}
		return names, nil
	}, time.Hour)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch chains",
		})
	}

	return c.JSON(chainNames)
}

// GetCycles gets all statistics cycles with Redis caching
func (h *Handler) GetCycles(c *fiber.Ctx) error {
	var cycleNames []string

	// Use cache with 1 hour expiration for metadata
	err := h.cache.GetMetadata(redis.CacheKeyStatCycles, &cycleNames, func() (interface{}, error) {
		var cycles []models.StatCycle
		if err := h.db.Find(&cycles).Error; err != nil {
			return nil, err
		}

		names := make([]string, len(cycles))
		for i, cycle := range cycles {
			names[i] = cycle.Name
		}
		return names, nil
	}, time.Hour)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch cycles",
		})
	}

	return c.JSON(cycleNames)
}

// GetAssetTypes gets all asset types with Redis caching
func (h *Handler) GetAssetTypes(c *fiber.Ctx) error {
	var assetTypeNames []string

	// Use cache with 1 hour expiration for metadata
	err := h.cache.GetMetadata(redis.CacheKeyAssetTypes, &assetTypeNames, func() (interface{}, error) {
		var assetTypes []models.AssetType
		if err := h.db.Find(&assetTypes).Error; err != nil {
			return nil, err
		}

		names := make([]string, len(assetTypes))
		for i, assetType := range assetTypes {
			names[i] = assetType.Name
		}
		return names, nil
	}, time.Hour)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch asset types",
		})
	}

	return c.JSON(assetTypeNames)
}

// GetReturnTypes gets all return types with Redis caching
func (h *Handler) GetReturnTypes(c *fiber.Ctx) error {
	var returnTypeNames []string

	// Use cache with 1 hour expiration for metadata
	err := h.cache.GetMetadata(redis.CacheKeyReturnTypes, &returnTypeNames, func() (interface{}, error) {
		var returnTypes []models.ReturnType
		if err := h.db.Find(&returnTypes).Error; err != nil {
			return nil, err
		}

		names := make([]string, len(returnTypes))
		for i, returnType := range returnTypes {
			names[i] = returnType.Name
		}
		return names, nil
	}, time.Hour)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch return types",
		})
	}

	return c.JSON(returnTypeNames)
}

// GetTokens gets token list with Redis caching
func (h *Handler) GetTokens(c *fiber.Ctx) error {
	chain := c.Query("chain")
	assetType := c.Query("asset_type")

	var tokenSymbols []string

	// Generate cache key with parameters
	cacheKey := redis.CacheKeyTokens.GenerateKey(chain, assetType)

	// Use cache with 30 minutes expiration for token lists
	err := h.cache.GetQueryResult(redis.CacheKey(cacheKey), &tokenSymbols, func() (interface{}, error) {
		queryBuilder := h.db.Table("dim_tokens").
			Select("dim_tokens.symbol").
			Joins("JOIN dim_chains ON dim_chains.id = dim_tokens.chain_id").
			Joins("JOIN dim_asset_types ON dim_asset_types.id = dim_tokens.asset_type_id")

		if chain != "" {
			queryBuilder = queryBuilder.Where("dim_chains.name = ?", chain)
		}

		if assetType != "" {
			queryBuilder = queryBuilder.Where("dim_asset_types.name = ?", assetType)
		}

		var tokens []struct {
			Symbol string `gorm:"column:symbol"`
		}

		if err := queryBuilder.Find(&tokens).Error; err != nil {
			return nil, err
		}

		symbols := make([]string, len(tokens))
		for i, token := range tokens {
			symbols[i] = token.Symbol
		}
		return symbols, nil
	}, 30*time.Minute)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch tokens",
		})
	}

	return c.JSON(tokenSymbols)
}
