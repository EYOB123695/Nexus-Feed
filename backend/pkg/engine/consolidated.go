package engine

import (
	"math"
	"sync"
	"time"

	"nexus-feed/backend/pkg/types"
)

// TakerFees maps an exchange to its taker fee as a fraction (0.001 is 0.1%).
type TakerFees map[string]float64

// ConsolidatedOrderBook aggregates order books across multiple exchanges for a single symbol.
// The dispatcher goroutine writes to it while HTTP handlers read it, so mu guards every field below it.
type ConsolidatedOrderBook struct {
	Symbol string
	fees   TakerFees

	mu          sync.RWMutex
	books       map[string]*OrderBook
	globalBids  *SkipList
	globalAsks  *SkipList
	lastUpdated time.Time
}

// NewConsolidatedOrderBook creates a new consolidated order book for a symbol.
func NewConsolidatedOrderBook(symbol string, fees TakerFees) *ConsolidatedOrderBook {
	return &ConsolidatedOrderBook{
		Symbol:      symbol,
		fees:        fees,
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
// then returns the resulting view and any arbitrage that is still profitable after fees.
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

	view := cb.snapshot(20)
	if view.BestRoute != nil && view.BestRoute.ProfitPct > 0 {
		return view, view.BestRoute
	}
	return view, nil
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

// bestRoute returns the most profitable way to buy on one exchange and sell on another after fees,
// or nil when no two exchanges have the needed prices. The profit can be negative.
// Callers must hold mu.
func (cb *ConsolidatedOrderBook) bestRoute() *types.ArbitrageOpportunity {
	var best *types.ArbitrageOpportunity

	for buyExchange, buyBook := range cb.books {
		ask, askQty := buyBook.GetBestAsk()
		if ask <= 0 {
			continue
		}
		for sellExchange, sellBook := range cb.books {
			bid, bidQty := sellBook.GetBestBid()
			if sellExchange == buyExchange || bid <= 0 {
				continue
			}

			cost := ask * (1 + cb.fees[buyExchange])
			proceeds := bid * (1 - cb.fees[sellExchange])
			netPct := (proceeds - cost) / cost * 100
			if best != nil && netPct <= best.ProfitPct {
				continue
			}

			grossPct := (bid - ask) / ask * 100
			best = &types.ArbitrageOpportunity{
				Symbol:          cb.Symbol,
				BuyExchange:     buyExchange,
				SellExchange:    sellExchange,
				BuyPrice:        ask,
				SellPrice:       bid,
				SpreadMargin:    bid - ask,
				GrossPct:        grossPct,
				FeesPct:         grossPct - netPct,
				ProfitPct:       netPct,
				VolumeAvailable: math.Min(bidQty, askQty),
				Timestamp:       cb.lastUpdated,
			}
		}
	}
	return best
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
		BestRoute:   cb.bestRoute(),
	}
}
