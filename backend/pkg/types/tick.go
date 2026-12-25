package types

import "time"

// UpdateKind says how a BookUpdate must be applied to an exchange's book.
type UpdateKind uint8

const (
	// UpdateSnapshot replaces everything previously known about the exchange's book.
	// Empty sides clear the book.
	UpdateSnapshot UpdateKind = iota
	// UpdateDelta changes only the listed levels. A quantity of zero removes a level.
	UpdateDelta
	// UpdateRate changes only how the exchange's prices are converted.
	UpdateRate
)

// Rate holds the factors that convert an exchange's prices to the market's currency.
// The sides differ because buying and selling a currency have different prices.
// Zero means the rate is unknown, which hides the exchange's prices.
type Rate struct {
	Bid float64
	Ask float64
}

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
	Rate            Rate // Only used by UpdateRate.
	Timestamp       time.Time
	IngestionMicros int64
}

type PriceLevel struct {
	Price     float64 `json:"price"`
	Quantity  float64 `json:"quantity"`
	Exchange  string  `json:"exchange"`
	UpdatedAt int64   `json:"updated_at"`
}

// ExchangeQuote is the best bid and ask of one exchange. A price of zero means none.
type ExchangeQuote struct {
	Exchange    string  `json:"exchange"`
	BidPrice    float64 `json:"bid_price"`
	BidQuantity float64 `json:"bid_quantity"`
	AskPrice    float64 `json:"ask_price"`
	AskQuantity float64 `json:"ask_quantity"`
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
	// Quotes holds every exchange's best prices, which can be too far from the global best to be in Bids or Asks.
	Quotes []ExchangeQuote `json:"quotes"`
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
