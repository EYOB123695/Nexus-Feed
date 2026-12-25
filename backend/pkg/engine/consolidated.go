package engine

import (
	"math"
	"sync"
	"time"

	"nexus-feed/backend/pkg/types"
)

// ConsolidatedOrderBook aggregates order books across multiple exchanges for a single symbol.
// The dispatcher goroutine writes to it while HTTP handlers read it, so mu guards every field below it.
type ConsolidatedOrderBook struct {
	Symbol string

	mu          sync.RWMutex
	books       map[string]*OrderBook
	globalBids  *SkipList
	globalAsks  *SkipList
	lastUpdated time.Time
}

// NewConsolidatedOrderBook creates a new consolidated order book for a symbol.
func NewConsolidatedOrderBook(symbol string) *ConsolidatedOrderBook {
	return &ConsolidatedOrderBook{
		Symbol:      symbol,
		books:       make(map[string]*OrderBook),
		globalBids:  NewSkipList(false), // Descending for Bids (Global Best Bid at head)
		globalAsks:  NewSkipList(true),  // Ascending for Asks (Global Best Ask at head)
		lastUpdated: time.Now(),
	}
}

// exchangeBook retrieves the OrderBook for an exchange or registers a new one. Callers must hold mu.
func (cb *ConsolidatedOrderBook) exchangeBook(exchange string) *OrderBook {
	book, exists := cb.books[exchange]
	if !exists {
		book = NewOrderBook(exchange, cb.Symbol)
		cb.books[exchange] = book
	}
	return book
}

// ApplyUpdate applies one exchange update to that exchange's book and to the global book,
// then returns the resulting view and any arbitrage between exchanges.
func (cb *ConsolidatedOrderBook) ApplyUpdate(update types.BookUpdate) (types.ConsolidatedBook, *types.ArbitrageOpportunity) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.lastUpdated = update.Timestamp
	if cb.lastUpdated.IsZero() {
		cb.lastUpdated = time.Now()
	}
	updatedAtMicros := cb.lastUpdated.UnixNano() / 1000

	book := cb.exchangeBook(update.Exchange)
	book.lastUpdated = cb.lastUpdated

	if update.Kind == types.UpdateSnapshot {
		cb.clearSide(cb.globalBids, book.bids)
		cb.clearSide(cb.globalAsks, book.asks)
		book.bids.Clear()
		book.asks.Clear()
	}

	for _, lvl := range update.Bids {
		book.bids.Set(lvl, update.Exchange, updatedAtMicros)
		cb.globalBids.Set(lvl, update.Exchange, updatedAtMicros)
	}
	for _, lvl := range update.Asks {
		book.asks.Set(lvl, update.Exchange, updatedAtMicros)
		cb.globalAsks.Set(lvl, update.Exchange, updatedAtMicros)
	}

	return cb.snapshot(20), cb.detectArbitrage()
}

// clearSide removes every level held by one exchange from a side of the global book.
func (cb *ConsolidatedOrderBook) clearSide(global, exchangeSide *SkipList) {
	for _, lvl := range exchangeSide.GetTopK(exchangeSide.Count()) {
		global.Delete(lvl.Price, lvl.Exchange)
	}
}

// ActiveExchanges returns the exchanges that currently have at least one price level.
func (cb *ConsolidatedOrderBook) ActiveExchanges() []string {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	active := make([]string, 0, len(cb.books))
	for name, book := range cb.books {
		if bids, asks := book.DepthCount(); bids+asks > 0 {
			active = append(active, name)
		}
	}
	return active
}

// detectArbitrage scans top-of-book across all registered exchanges to find crossed markets.
// Callers must hold mu.
func (cb *ConsolidatedOrderBook) detectArbitrage() *types.ArbitrageOpportunity {
	if len(cb.books) < 2 {
		return nil
	}

	var bestBuyExchange string
	var lowestAskPrice float64 = math.MaxFloat64
	var lowestAskQty float64

	var bestSellExchange string
	var highestBidPrice float64 = 0.0
	var highestBidQty float64

	for exName, book := range cb.books {
		bidPrice, bidQty := book.GetBestBid()
		askPrice, askQty := book.GetBestAsk()

		if bidPrice > highestBidPrice {
			highestBidPrice = bidPrice
			highestBidQty = bidQty
			bestSellExchange = exName
		}

		if askPrice > 0 && askPrice < lowestAskPrice {
			lowestAskPrice = askPrice
			lowestAskQty = askQty
			bestBuyExchange = exName
		}
	}

	if highestBidPrice > 0 && lowestAskPrice < math.MaxFloat64 && bestSellExchange != bestBuyExchange {
		if highestBidPrice > lowestAskPrice {
			spreadMargin := highestBidPrice - lowestAskPrice
			profitPct := (spreadMargin / lowestAskPrice) * 100.0
			volumeAvail := math.Min(highestBidQty, lowestAskQty)

			return &types.ArbitrageOpportunity{
				Symbol:          cb.Symbol,
				BuyExchange:     bestBuyExchange,
				SellExchange:    bestSellExchange,
				BuyPrice:        lowestAskPrice,
				SellPrice:       highestBidPrice,
				SpreadMargin:    spreadMargin,
				ProfitPct:       profitPct,
				VolumeAvailable: volumeAvail,
				Timestamp:       cb.lastUpdated,
			}
		}
	}

	return nil
}

// GetSnapshot generates a ConsolidatedBook snapshot with the specified depth of bids and asks.
func (cb *ConsolidatedOrderBook) GetSnapshot(depth int) types.ConsolidatedBook {
	if depth <= 0 {
		depth = 20
	}

	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.snapshot(depth)
}

// snapshot builds the consolidated view. Callers must hold mu.
func (cb *ConsolidatedOrderBook) snapshot(depth int) types.ConsolidatedBook {
	bestBidPrice, _, _ := cb.globalBids.PeekBest()
	bestAskPrice, _, _ := cb.globalAsks.PeekBest()

	var midPrice, spread, spreadPct float64
	if bestBidPrice > 0 && bestAskPrice > 0 {
		spread = bestAskPrice - bestBidPrice
		midPrice = (bestAskPrice + bestBidPrice) / 2.0
		if midPrice > 0 {
			spreadPct = (spread / midPrice) * 100.0
		}
	}

	return types.ConsolidatedBook{
		Symbol:      cb.Symbol,
		BestBid:     bestBidPrice,
		BestAsk:     bestAskPrice,
		MidPrice:    midPrice,
		Spread:      spread,
		SpreadPct:   spreadPct,
		Bids:        cb.globalBids.GetTopK(depth),
		Asks:        cb.globalAsks.GetTopK(depth),
		LastUpdated: cb.lastUpdated,
	}
}
