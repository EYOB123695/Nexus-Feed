package engine

import (
	"maps"
	"math"
	"slices"
	"sync"
	"time"

	"nexus-feed/backend/pkg/types"
)

// viewDepth is how many levels per side are sent downstream after every update.
const viewDepth = 50

// TakerFees maps an exchange to its taker fee as a fraction (0.001 is 0.1%).
type TakerFees map[string]float64

// ConsolidatedOrderBook aggregates order books across multiple exchanges for a single symbol.
// The dispatcher goroutine writes to it while HTTP handlers read it, so mu guards every field below it.
type ConsolidatedOrderBook struct {
	Symbol string
	fees   TakerFees

	mu          sync.RWMutex
	books       map[string]*OrderBook
	lastUpdated time.Time
}

// NewConsolidatedOrderBook creates a new consolidated order book for a symbol.
func NewConsolidatedOrderBook(symbol string, fees TakerFees) *ConsolidatedOrderBook {
	return &ConsolidatedOrderBook{
		Symbol:      symbol,
		fees:        fees,
		books:       make(map[string]*OrderBook),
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

// ApplyUpdate applies one exchange update to that exchange's book, then returns the resulting merged view
// and any arbitrage that is still profitable after fees.
func (cb *ConsolidatedOrderBook) ApplyUpdate(update types.BookUpdate) (types.ConsolidatedBook, *types.ArbitrageOpportunity) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.lastUpdated = update.Timestamp
	if cb.lastUpdated.IsZero() {
		cb.lastUpdated = time.Now()
	}
	cb.exchangeBook(update.Exchange).Apply(update, cb.lastUpdated.UnixMicro())

	view := cb.snapshot(viewDepth)
	if view.BestRoute != nil && view.BestRoute.ProfitPct > 0 {
		return view, view.BestRoute
	}
	return view, nil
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

// BestRoute returns the most profitable way to buy on one exchange and sell on another after fees,
// or nil when no two exchanges have the needed prices. The profit can be negative.
func BestRoute(quotes []types.ExchangeQuote, fees TakerFees) *types.ArbitrageOpportunity {
	var best *types.ArbitrageOpportunity

	for _, buy := range quotes {
		if buy.AskPrice <= 0 {
			continue
		}
		for _, sell := range quotes {
			if sell.Exchange == buy.Exchange || sell.BidPrice <= 0 {
				continue
			}

			cost := buy.AskPrice * (1 + fees[buy.Exchange])
			proceeds := sell.BidPrice * (1 - fees[sell.Exchange])
			netPct := (proceeds - cost) / cost * 100
			if best != nil && netPct <= best.ProfitPct {
				continue
			}

			spread := sell.BidPrice - buy.AskPrice
			grossPct := spread / buy.AskPrice * 100
			best = &types.ArbitrageOpportunity{
				BuyExchange:     buy.Exchange,
				SellExchange:    sell.Exchange,
				BuyPrice:        buy.AskPrice,
				SellPrice:       sell.BidPrice,
				SpreadMargin:    spread,
				GrossPct:        grossPct,
				FeesPct:         grossPct - netPct,
				ProfitPct:       netPct,
				VolumeAvailable: math.Min(sell.BidQuantity, buy.AskQuantity),
			}
		}
	}
	return best
}

// GetSnapshot generates a ConsolidatedBook snapshot with the specified depth of bids and asks.
func (cb *ConsolidatedOrderBook) GetSnapshot(depth int) types.ConsolidatedBook {
	if depth <= 0 {
		depth = viewDepth
	}

	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.snapshot(depth)
}

// snapshot builds the consolidated view. Callers must hold mu.
func (cb *ConsolidatedOrderBook) snapshot(depth int) types.ConsolidatedBook {
	exchanges := slices.Sorted(maps.Keys(cb.books))
	quotes := make([]types.ExchangeQuote, len(exchanges))
	bidSides := make([][]types.PriceLevel, len(exchanges))
	askSides := make([][]types.PriceLevel, len(exchanges))
	for i, exchange := range exchanges {
		book := cb.books[exchange]
		quotes[i].Exchange = exchange
		quotes[i].BidPrice, quotes[i].BidQuantity = book.GetBestBid()
		quotes[i].AskPrice, quotes[i].AskQuantity = book.GetBestAsk()
		bidSides[i] = book.TopBids(depth)
		askSides[i] = book.TopAsks(depth)
	}

	view := types.ConsolidatedBook{
		Symbol:      cb.Symbol,
		Bids:        mergeSides(bidSides, depth, func(a, b float64) bool { return a > b }),
		Asks:        mergeSides(askSides, depth, func(a, b float64) bool { return a < b }),
		LastUpdated: cb.lastUpdated,
		Quotes:      quotes,
		BestRoute:   BestRoute(quotes, cb.fees),
	}
	if view.BestRoute != nil {
		view.BestRoute.Symbol = cb.Symbol
		view.BestRoute.Timestamp = cb.lastUpdated
	}
	if len(view.Bids) > 0 {
		view.BestBid = view.Bids[0].Price
	}
	if len(view.Asks) > 0 {
		view.BestAsk = view.Asks[0].Price
	}
	if view.BestBid > 0 && view.BestAsk > 0 {
		view.Spread = view.BestAsk - view.BestBid
		view.MidPrice = (view.BestAsk + view.BestBid) / 2
		view.SpreadPct = view.Spread / view.MidPrice * 100
	}
	return view
}

// mergeSides combines the exchanges' sorted levels into one sorted list of at most depth levels.
// Equal prices keep the order of the exchanges.
func mergeSides(sides [][]types.PriceLevel, depth int, better func(a, b float64) bool) []types.PriceLevel {
	merged := make([]types.PriceLevel, 0, depth)
	for len(merged) < depth {
		best := -1
		for i, side := range sides {
			if len(side) > 0 && (best < 0 || better(side[0].Price, sides[best][0].Price)) {
				best = i
			}
		}
		if best < 0 {
			break
		}
		merged = append(merged, sides[best][0])
		sides[best] = sides[best][1:]
	}
	return merged
}
