package schemas

import (
	"time"
)

// VolTxnsQuery 交易量查询请求
type VolTxnsQuery struct {
	FromDate time.Time `json:"from_date" validate:"required"`
	ToDate   time.Time `json:"to_date" validate:"required"`
	Chain    string    `json:"chain" validate:"required"`
	Cycle    string    `json:"cycle" validate:"required"`
}

// YieldQuery 收益查询请求
type YieldQuery struct {
	Date       time.Time `json:"date" validate:"required"`
	Chain      *string   `json:"chain,omitempty"`
	AssetType  *string   `json:"asset_type,omitempty"`
	ReturnType *string   `json:"return_type,omitempty"`
	Token      *string   `json:"token,omitempty"`
	Page       int       `json:"page" validate:"min=1"`
	PageSize   int       `json:"page_size" validate:"min=1,max=100"`
}

// VolTxnsResponse 交易量响应
type VolTxnsResponse struct {
	Time    time.Time `json:"time"`
	Volume  float64   `json:"volume"`
	YoY     *float64  `json:"yoy,omitempty"`
	QoQ     *float64  `json:"qoq,omitempty"`
	Txns    int       `json:"txns"`
	TxnsYoY *float64  `json:"txns_yoy,omitempty"`
	TxnsQoQ *float64  `json:"txns_qoq,omitempty"`
	Token   *string   `json:"token,omitempty"`
	Chain   *string   `json:"chain,omitempty"`
}

// YieldResponse 收益响应
type YieldResponse struct {
	Token      string    `json:"token"`
	APY        float64   `json:"apy"`
	TVLUSD     float64   `json:"tvl_usd"`
	PriceUSD   float64   `json:"price_usd"`
	Chain      string    `json:"chain"`
	ReturnType string    `json:"return_type"`
	Vol24HUSD  float64   `json:"vol_24h_usd"`
	Txns24H    int       `json:"txns_24h"`
	AssetType  string    `json:"asset_type"`
	Date       time.Time `json:"date"`
}

// PaginatedResponse 分页响应
type PaginatedResponse struct {
	Total      int  `json:"total"`
	Page       int  `json:"page"`
	PageSize   int  `json:"page_size"`
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_prev"`
}

// VolTxnsListResponse 交易量列表响应
type VolTxnsListResponse struct {
	Data  []VolTxnsResponse `json:"data"`
	Total int               `json:"total"`
}

// YieldListResponse 收益列表响应
type YieldListResponse struct {
	PaginatedResponse
	Data []YieldResponse `json:"data"`
}

// TokensQuery 代币查询请求
type TokensQuery struct {
	Chain     *string `json:"chain,omitempty"`
	AssetType *string `json:"asset_type,omitempty"`
}
