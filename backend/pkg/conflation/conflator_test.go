package conflation

import (
	"testing"
	"time"

	"nexus-feed/backend/pkg/types"
)

func TestFlushKeepsLatestBookAndEveryTrade(t *testing.T) {
	calls := 0
	c := NewConflator(time.Hour, func(books []types.ConsolidatedBook, _ []*types.ArbitrageOpportunity, trades []types.Trade) {
		calls++
		if calls == 1 {
			if len(books) != 1 || books[0].BestBid != 2 {
				t.Errorf("books = %+v, want only the latest", books)
			}
			if len(trades) != 2 || trades[0].ID != "a" || trades[1].ID != "b" {
				t.Errorf("trades = %+v, want a and b", trades)
			}
		} else if len(books) != 0 || len(trades) != 1 {
			t.Errorf("second batch has %d books and %d trades, want 0 and 1", len(books), len(trades))
		}
	})
	c.Push(types.ConsolidatedBook{Symbol: "BTC-USDT", BestBid: 1}, nil)
	c.Push(types.ConsolidatedBook{Symbol: "BTC-USDT", BestBid: 2}, nil)
	c.PushTrade(types.Trade{ID: "a"})
	c.PushTrade(types.Trade{ID: "b"})
	c.Flush()
	c.PushTrade(types.Trade{ID: "c"})
	c.Flush()
	c.Flush() // Nothing new, so nothing is sent.
	if calls != 2 {
		t.Errorf("sent %d batches, want 2", calls)
	}
}
