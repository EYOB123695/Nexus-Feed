package types

import "time"

// UpdateKind says how a BookUpdate must be applied to an exchange's book.
type UpdateKind uint8

const (
	// UpdateSnapshot replaces everything previously known about the exchange's book.
	// Top-of-book feeds use it with one level per side; empty sides clear the book.
	UpdateSnapshot UpdateKind = iota
	// UpdateDelta changes only the listed levels. A quantity of zero removes a level.
	UpdateDelta
)

// Level is one price and the quantity available at it.
type Level struct {
	Price    float64
	Quantity float64
}

// BookUpdate is one atomic change to a single exchange's book for one symbol.
// Both sides travel together so the engine never sees half of a quote.
type BookUpdate struct {
	Kind            UpdateKind
	Exchange        string
	Symbol          string
	Bids            []Level
	Asks            []Level
	Timestamp       time.Time
	IngestionMicros int64
}

type PriceLevel struct {
	Price     float64 `json:"price"`
	Quantity  float64 `json:"quantity"`
	Exchange  string  `json:"exchange"`
	UpdatedAt int64   `json:"updated_at"`
}
type OrderBookSnapshot struct {
	Symbol    string       `json:"symbol"`
	Exchange  string       `json:"exchange"`
	Bids      []PriceLevel `json:"bids"`
	Asks      []PriceLevel `json:"asks"`
	Timestamp time.Time    `json:"timestamp"`
}

type ConsolidatedBook struct {
	Symbol      string       `json:"symbol"`
	BestBid     float64      `json:"best_bid"`
	BestAsk     float64      `json:"best_ask"`
	MidPrice    float64      `json:"mid_price"`
	Spread      float64      `json:"spread"`
	SpreadPct   float64      `json:"spread_pct"`
	Bids        []PriceLevel `json:"bids"`
	Asks        []PriceLevel `json:"asks"`
	LastUpdated time.Time    `json:"last_updated"`
	// BestRoute is the best cross-exchange trade right now, even when it loses money.
	BestRoute *ArbitrageOpportunity `json:"best_route,omitempty"`
}

// ArbitrageOpportunity describes buying on one exchange and selling on another at the
// current best prices, assuming both orders pay the taker fee.
type ArbitrageOpportunity struct {
	Symbol          string    `json:"symbol"`
	BuyExchange     string    `json:"buy_exchange"`
	SellExchange    string    `json:"sell_exchange"`
	BuyPrice        float64   `json:"buy_price"`
	SellPrice       float64   `json:"sell_price"`
	SpreadMargin    float64   `json:"spread_margin"` // SellPrice - BuyPrice, before fees
	GrossPct        float64   `json:"gross_pct"`     // percent of the buy price, before fees
	FeesPct         float64   `json:"fees_pct"`      // GrossPct - ProfitPct
	ProfitPct       float64   `json:"profit_pct"`    // percent of the total cost, after fees
	VolumeAvailable float64   `json:"volume_available"`
	Timestamp       time.Time `json:"timestamp"`
}

type SystemMetrics struct {
	TicksProcessed       uint64  `json:"ticks_processed"`
	MessagesPerSec       float64 `json:"messages_per_sec"`
	AverageLatencyMicros float64 `json:"average_latency_micros"`
	BufferSaturationPct  float64 `json:"buffer_saturation_pct"`
	ActiveExchanges      int     `json:"active_exchanges"`
	LastAuditTime        int64   `json:"last_audit_time"`
}
