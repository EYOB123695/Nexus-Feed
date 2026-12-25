package stream

import (
	"strconv"
	"testing"

	"nexus-feed/backend/pkg/types"
)

func TestRecentTradesKeepsTheLatestPerMarket(t *testing.T) {
	hub := NewHub()
	if trades := hub.RecentTrades("BTC-USDT"); trades == nil || len(trades) != 0 {
		t.Errorf("before any trade = %#v, want an empty list", trades)
	}
	for i := range tradeLogSize + 5 {
		hub.BroadcastTrades([]types.Trade{
			{ID: strconv.Itoa(i), Symbol: "BTC-USDT"},
			{ID: strconv.Itoa(i), Symbol: "ETH-USDT"},
		})
	}
	trades := hub.RecentTrades("BTC-USDT")
	if len(trades) != tradeLogSize || trades[0].ID != "5" || trades[len(trades)-1].ID != "64" {
		t.Errorf("got %d trades from %s to %s, want 60 from 5 to 64", len(trades), trades[0].ID, trades[len(trades)-1].ID)
	}
}
