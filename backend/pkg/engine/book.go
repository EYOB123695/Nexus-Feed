package engine

import (
	"nexus-feed/backend/pkg/types"
)

// OrderBook represents a high-performance L2 order book for a single exchange and symbol.
// Levels are stored in the exchange's own currency and converted when they are read,
// so a new exchange rate costs one update however deep the book is.
type OrderBook struct {
	Exchange string
	Symbol   string
	bids     *SkipList
	asks     *SkipList
	rate     types.Rate
}

// NewOrderBook creates a new OrderBook instance for a specific exchange and symbol.
func NewOrderBook(exchange, symbol string) *OrderBook {
	return &OrderBook{
		Exchange: exchange,
		Symbol:   symbol,
		bids:     NewSkipList(false), // false = Descending order (highest buyer first -> Best Bid at head)
		asks:     NewSkipList(true),  // true  = Ascending order (lowest seller first -> Best Ask at head)
		rate:     types.Rate{Bid: 1, Ask: 1},
	}
}

// Apply changes the book as described by the update's kind.
func (ob *OrderBook) Apply(update types.BookUpdate, updatedAtMicros int64) {
	switch update.Kind {
	case types.UpdateRate:
		ob.rate = update.Rate
		return
	case types.UpdateSnapshot:
		ob.bids.Clear()
		ob.asks.Clear()
	}
	for _, lvl := range update.Bids {
		ob.bids.Set(lvl, ob.Exchange, updatedAtMicros)
	}
	for _, lvl := range update.Asks {
		ob.asks.Set(lvl, ob.Exchange, updatedAtMicros)
	}
}

// GetBestBid returns the highest converted price willing to buy and its quantity in instant O(1) time.
// The price is zero when there are no bids or the exchange rate is unknown.
func (ob *OrderBook) GetBestBid() (float64, float64) {
	price, qty, _ := ob.bids.PeekBest()
	return price * ob.rate.Bid, qty
}

// GetBestAsk returns the lowest converted price willing to sell and its quantity in instant O(1) time.
// The price is zero when there are no asks or the exchange rate is unknown.
func (ob *OrderBook) GetBestAsk() (float64, float64) {
	price, qty, _ := ob.asks.PeekBest()
	return price * ob.rate.Ask, qty
}

// TopBids returns the best k bids with converted prices, best first.
func (ob *OrderBook) TopBids(k int) []types.PriceLevel {
	return convertedLevels(ob.bids, k, ob.rate.Bid)
}

// TopAsks returns the best k asks with converted prices, best first.
func (ob *OrderBook) TopAsks(k int) []types.PriceLevel {
	return convertedLevels(ob.asks, k, ob.rate.Ask)
}

// convertedLevels returns nothing while the exchange rate is unknown.
func convertedLevels(side *SkipList, k int, rate float64) []types.PriceLevel {
	if rate <= 0 {
		return nil
	}
	levels := side.GetTopK(k)
	for i := range levels {
		levels[i].Price *= rate
	}
	return levels
}

// DepthCount returns the total number of active bid and ask price levels.
func (ob *OrderBook) DepthCount() (int, int) {
	return ob.bids.Count(), ob.asks.Count()
}
