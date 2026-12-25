package engine

import (
	"math"
	"sync"
	"testing"

	"nexus-feed/backend/pkg/types"
)

func quote(exchange string, bid, bidQty, ask, askQty float64) types.BookUpdate {
	return types.BookUpdate{
		Kind:     types.UpdateSnapshot,
		Exchange: exchange,
		Symbol:   "BTC-USDT",
		Bids:     []types.Level{{Price: bid, Quantity: bidQty}},
		Asks:     []types.Level{{Price: ask, Quantity: askQty}},
	}
}

func TestSnapshotReplacesOldPrices(t *testing.T) {
	cb := NewConsolidatedOrderBook("BTC-USDT", nil)
	cb.ApplyUpdate(quote("binance", 100, 1, 101, 1))
	cb.ApplyUpdate(quote("coinbase", 100, 1, 101, 1))

	// The market falls. Nothing at 100/101 may survive on either exchange.
	cb.ApplyUpdate(quote("binance", 90, 1, 91, 1))
	book, arb := cb.ApplyUpdate(quote("coinbase", 90, 1, 91, 1))

	if book.BestBid != 90 || book.BestAsk != 91 {
		t.Errorf("best bid/ask = %v/%v, want 90/91", book.BestBid, book.BestAsk)
	}
	if len(book.Bids) != 2 || len(book.Asks) != 2 {
		t.Errorf("got %d bids and %d asks, want 2 of each", len(book.Bids), len(book.Asks))
	}
	if arb != nil {
		t.Errorf("reported arbitrage in an uncrossed market: %+v", arb)
	}
}

func TestSamePriceKeepsBothExchanges(t *testing.T) {
	cb := NewConsolidatedOrderBook("BTC-USDT", nil)
	cb.ApplyUpdate(quote("binance", 100, 2, 101, 1))
	book, _ := cb.ApplyUpdate(quote("coinbase", 100, 3, 101, 1))

	got := map[string]float64{}
	for _, lvl := range book.Bids {
		got[lvl.Exchange] = lvl.Quantity
	}
	if len(book.Bids) != 2 || got["binance"] != 2 || got["coinbase"] != 3 {
		t.Fatalf("bids = %+v, want binance 2 and coinbase 3", book.Bids)
	}

	// Moving one exchange away must leave the other's level at that price alone.
	book, _ = cb.ApplyUpdate(quote("binance", 99, 1, 101, 1))
	if book.Bids[0].Exchange != "coinbase" || book.Bids[0].Price != 100 || book.Bids[0].Quantity != 3 {
		t.Errorf("best bid = %+v, want coinbase 3 @ 100", book.Bids[0])
	}
}

func TestDetectsRealArbitrage(t *testing.T) {
	cb := NewConsolidatedOrderBook("BTC-USDT", nil)
	cb.ApplyUpdate(quote("binance", 99, 1, 100, 5))
	_, arb := cb.ApplyUpdate(quote("coinbase", 102, 2, 103, 1))

	if arb == nil {
		t.Fatal("no arbitrage reported for a crossed market")
	}
	if arb.BuyExchange != "binance" || arb.SellExchange != "coinbase" ||
		arb.SpreadMargin != 2 || arb.VolumeAvailable != 2 {
		t.Errorf("unexpected opportunity: %+v", arb)
	}
}

func TestEmptySnapshotRemovesDisconnectedExchange(t *testing.T) {
	cb := NewConsolidatedOrderBook("BTC-USDT", nil)
	cb.ApplyUpdate(quote("binance", 99, 1, 100, 1))
	cb.ApplyUpdate(quote("coinbase", 102, 1, 103, 1))

	book, arb := cb.ApplyUpdate(types.BookUpdate{Kind: types.UpdateSnapshot, Exchange: "coinbase"})

	if arb != nil {
		t.Errorf("reported arbitrage against a disconnected exchange: %+v", arb)
	}
	if book.BestBid != 99 || book.BestAsk != 100 {
		t.Errorf("best bid/ask = %v/%v, want 99/100", book.BestBid, book.BestAsk)
	}
	if active := cb.ActiveExchanges(); len(active) != 1 || active[0] != "binance" {
		t.Errorf("active exchanges = %v, want [binance]", active)
	}
}

func TestDeltaChangesOnlyListedLevels(t *testing.T) {
	cb := NewConsolidatedOrderBook("BTC-USDT", nil)
	cb.ApplyUpdate(types.BookUpdate{
		Kind:     types.UpdateSnapshot,
		Exchange: "binance",
		Bids:     []types.Level{{Price: 100, Quantity: 1}, {Price: 99, Quantity: 1}, {Price: 98, Quantity: 1}},
	})
	book, _ := cb.ApplyUpdate(types.BookUpdate{
		Kind:     types.UpdateDelta,
		Exchange: "binance",
		Bids:     []types.Level{{Price: 100, Quantity: 0}, {Price: 99, Quantity: 7}},
	})

	if len(book.Bids) != 2 || book.Bids[0].Price != 99 || book.Bids[0].Quantity != 7 || book.Bids[1].Price != 98 {
		t.Errorf("bids = %+v, want 7 @ 99 then 1 @ 98", book.Bids)
	}
}

func TestArbitrageMustBeatFees(t *testing.T) {
	fees := TakerFees{"binance": 0.01, "coinbase": 0.02}
	tests := []struct {
		name          string
		coinbaseBid   float64
		wantAlert     bool
		wantProfitPct float64
	}{
		// Buying at 100 costs 101 with fees. Selling returns 98% of the bid.
		{"gap smaller than fees", 102, false, (99.96 - 101) / 101 * 100},
		{"gap larger than fees", 105, true, (102.9 - 101) / 101 * 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cb := NewConsolidatedOrderBook("BTC-USDT", fees)
			cb.ApplyUpdate(quote("binance", 99, 1, 100, 1))
			book, arb := cb.ApplyUpdate(quote("coinbase", tt.coinbaseBid, 1, 110, 1))

			if (arb != nil) != tt.wantAlert {
				t.Errorf("alert = %+v, want alert: %v", arb, tt.wantAlert)
			}
			route := book.BestRoute
			if route == nil || route.BuyExchange != "binance" || route.SellExchange != "coinbase" {
				t.Fatalf("best route = %+v, want binance to coinbase", route)
			}
			if math.Abs(route.ProfitPct-tt.wantProfitPct) > 1e-9 {
				t.Errorf("profit = %v%%, want %v%%", route.ProfitPct, tt.wantProfitPct)
			}
			if math.Abs(route.GrossPct-route.FeesPct-route.ProfitPct) > 1e-9 {
				t.Errorf("gross - fees != net: %+v", route)
			}
		})
	}
}

// Run with -race: the HTTP handlers read a book while the dispatcher writes to it.
func TestConcurrentReadsAndWrites(t *testing.T) {
	cb := NewConsolidatedOrderBook("BTC-USDT", nil)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			p := 100 + float64(i%10)
			cb.ApplyUpdate(quote("binance", p, 1, p+1, 1))
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			// A half-applied quote would show up as anything other than a spread of 1.
			if book := cb.GetSnapshot(50); len(book.Bids) > 0 && book.Spread != 1 {
				t.Errorf("read a half-applied quote: %+v", book)
				return
			}
			cb.ActiveExchanges()
		}
	}()
	wg.Wait()
}

func TestRateConvertsPricesWithoutResendingThem(t *testing.T) {
	cb := NewConsolidatedOrderBook("BTC-USDT", nil)
	rate := func(bid, ask float64) types.ConsolidatedBook {
		book, _ := cb.ApplyUpdate(types.BookUpdate{
			Kind: types.UpdateRate, Exchange: "coinbase", Rate: types.Rate{Bid: bid, Ask: ask},
		})
		return book
	}

	rate(0, 0)
	if book, _ := cb.ApplyUpdate(quote("coinbase", 100, 2, 110, 3)); len(book.Bids)+len(book.Asks) != 0 || book.BestRoute != nil {
		t.Fatalf("showed prices before the rate was known: %+v", book)
	}
	if book := rate(2, 3); book.BestBid != 200 || book.BestAsk != 330 || book.Quotes[0].BidQuantity != 2 {
		t.Errorf("converted book = %+v, want 200/330", book)
	}
	// Changes still use the exchange's own prices, and a new rate starts from those.
	cb.ApplyUpdate(types.BookUpdate{Kind: types.UpdateDelta, Exchange: "coinbase", Bids: []types.Level{{Price: 100}, {Price: 90, Quantity: 1}}})
	if book := rate(1, 1); len(book.Bids) != 1 || book.BestBid != 90 || book.BestAsk != 110 {
		t.Errorf("book after delta and new rate = %+v, want 90/110", book)
	}
}

func TestMergesDeepBooksInPriceOrder(t *testing.T) {
	cb := NewConsolidatedOrderBook("BTC-USDT", nil)
	deep := func(exchange string, start float64) types.BookUpdate {
		update := types.BookUpdate{Kind: types.UpdateSnapshot, Exchange: exchange}
		for i := 0.0; i < 100; i++ {
			update.Bids = append(update.Bids, types.Level{Price: start - 2*i, Quantity: 1})
			update.Asks = append(update.Asks, types.Level{Price: start + 5 + 2*i, Quantity: 1})
		}
		return update
	}
	cb.ApplyUpdate(deep("binance", 1000))
	book, _ := cb.ApplyUpdate(deep("coinbase", 999))

	if len(book.Bids) != viewDepth || len(book.Asks) != viewDepth {
		t.Fatalf("got %d bids and %d asks, want %d", len(book.Bids), len(book.Asks), viewDepth)
	}
	for i := range book.Bids {
		if want := 1000 - float64(i); book.Bids[i].Price != want {
			t.Fatalf("bid %d = %v, want %v", i, book.Bids[i].Price, want)
		}
		if want := 1004 + float64(i); book.Asks[i].Price != want {
			t.Fatalf("ask %d = %v, want %v", i, book.Asks[i].Price, want)
		}
	}
}
