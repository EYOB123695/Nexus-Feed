package ingestion

import (
	"math"
	"testing"

	"nexus-feed/backend/pkg/types"
)

func usdQuote(symbol string, bid, ask float64) types.BookUpdate {
	return types.BookUpdate{
		Symbol: symbol,
		Bids:   []types.Level{{Price: bid, Quantity: 2}},
		Asks:   []types.Level{{Price: ask, Quantity: 3}},
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestConverterWaitsForRateThenReprices(t *testing.T) {
	c := newUSDTConverter()
	if _, ok := c.convert(usdQuote("BTC-USDT", 100, 101)); ok {
		t.Fatal("converted a quote before the USDT rate was known")
	}

	updates := c.setRate(usdQuote("USDT", 0.5, 0.8))
	if len(updates) != 1 {
		t.Fatalf("got %d updates, want the waiting quote", len(updates))
	}
	// Selling uses the USDT ask (100 / 0.8) and buying uses the USDT bid (101 / 0.5).
	if got := updates[0].Bids[0]; !near(got.Price, 125) || got.Quantity != 2 {
		t.Errorf("bid = %+v, want 2 @ 125", got)
	}
	if got := updates[0].Asks[0]; !near(got.Price, 202) || got.Quantity != 3 {
		t.Errorf("ask = %+v, want 3 @ 202", got)
	}

	// A later rate must apply to the original USD price, not the converted one.
	updates = c.setRate(usdQuote("USDT", 1, 1))
	if len(updates) != 1 || !near(updates[0].Bids[0].Price, 100) || !near(updates[0].Asks[0].Price, 101) {
		t.Errorf("repriced quote = %+v, want 100/101", updates)
	}
}

func TestConverterIgnoresUselessRates(t *testing.T) {
	c := newUSDTConverter()
	c.convert(usdQuote("BTC-USDT", 100, 101))
	c.setRate(usdQuote("USDT", 1, 1))

	if updates := c.setRate(usdQuote("USDT", 1, 1)); updates != nil {
		t.Errorf("an unchanged rate produced %d updates", len(updates))
	}
	c.setRate(types.BookUpdate{Bids: []types.Level{{Price: 0.5}}})
	if update, _ := c.convert(usdQuote("BTC-USDT", 100, 101)); !near(update.Bids[0].Price, 100) {
		t.Errorf("a one-sided rate changed the conversion: %+v", update)
	}
}
