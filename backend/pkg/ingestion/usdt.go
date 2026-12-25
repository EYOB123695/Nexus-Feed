package ingestion

import "nexus-feed/backend/pkg/types"

// usdtProductID is the Coinbase market that prices one USDT in US dollars.
const usdtProductID = "USDT-USD"

// usdtConverter turns Coinbase's USD quotes into USDT so they can be compared with Binance.
// It uses the price each trade would really get: selling a coin for USD means buying USDT at
// the ask, and buying a coin with USD means selling USDT at the bid.
type usdtConverter struct {
	bid, ask float64
	// quotes holds the latest USD quote per symbol, to reprice it when the rate moves.
	quotes map[string]types.BookUpdate
}

func newUSDTConverter() *usdtConverter {
	return &usdtConverter{quotes: make(map[string]types.BookUpdate)}
}

// convert returns the quote in USDT. It reports false until a USDT rate is known.
func (c *usdtConverter) convert(quote types.BookUpdate) (types.BookUpdate, bool) {
	c.quotes[quote.Symbol] = quote
	if c.bid <= 0 || c.ask <= 0 {
		return types.BookUpdate{}, false
	}
	quote.Bids = scalePrices(quote.Bids, 1/c.ask)
	quote.Asks = scalePrices(quote.Asks, 1/c.bid)
	return quote, true
}

// setRate stores a new USDT-USD quote and returns every known quote repriced with it.
// A one-sided quote is ignored, and nothing is returned when the rate has not changed.
func (c *usdtConverter) setRate(rate types.BookUpdate) []types.BookUpdate {
	if len(rate.Bids) == 0 || len(rate.Asks) == 0 {
		return nil
	}
	bid, ask := rate.Bids[0].Price, rate.Asks[0].Price
	if bid == c.bid && ask == c.ask {
		return nil
	}
	c.bid, c.ask = bid, ask

	updates := make([]types.BookUpdate, 0, len(c.quotes))
	for _, quote := range c.quotes {
		if update, ok := c.convert(quote); ok {
			// Measure latency from the rate message that caused this update.
			update.IngestionMicros = rate.IngestionMicros
			updates = append(updates, update)
		}
	}
	return updates
}

func scalePrices(levels []types.Level, factor float64) []types.Level {
	scaled := make([]types.Level, len(levels))
	for i, lvl := range levels {
		scaled[i] = types.Level{Price: lvl.Price * factor, Quantity: lvl.Quantity}
	}
	return scaled
}
