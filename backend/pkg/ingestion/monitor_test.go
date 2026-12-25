package ingestion

import (
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"nexus-feed/backend/pkg/types"
)

func TestSilentFeedLosesItsPricesAndRecovers(t *testing.T) {
	ctx, dispatcher := startEngine(t)
	stream := fakeExchange(t, func(conn *websocket.Conn, connection int32) {
		conn.WriteJSON(coinbaseMessage{Channel: "ticker", SequenceNum: 0, Events: []coinbaseEvent{{
			Tickers: []coinbaseTicker{{ProductID: usdtProductID, BestBid: "1", BestAsk: "1"}},
		}}})
		price := "100"
		if connection > 1 {
			price = "101"
		}
		conn.WriteJSON(coinbaseLevels(1, "snapshot", "bid", price, "1"))
		// The connection stays open, but nothing else is ever sent.
	})

	adapter := NewCoinbaseAdapter([]string{"BTC-USDT"}, dispatcher, func(types.Trade) {})
	adapter.streamURL = stream
	adapter.monitor.silenceLimit = 300 * time.Millisecond
	if status := adapter.Health().Status; status != types.FeedOffline {
		t.Errorf("status before connecting = %q, want offline", status)
	}
	go adapter.Start(ctx)

	waitForBids(t, dispatcher, [2]float64{100, 1})
	if status := adapter.Health().Status; status != types.FeedLive {
		t.Errorf("status while streaming = %q, want live", status)
	}
	waitForBids(t, dispatcher)
	waitForBids(t, dispatcher, [2]float64{101, 1})
	if health := adapter.Health(); health.Reconnects != 1 || health.MissedUpdates != 0 {
		t.Errorf("health = %+v, want 1 reconnect and no missed updates", health)
	}
}

func TestHealthStatus(t *testing.T) {
	m := newFeedMonitor("binance")
	m.lastMessageAt = time.Now().Add(-3 * time.Second)
	if health := m.health(); health.Status != types.FeedDelayed || health.LastMessageAgeMillis < 3000 {
		t.Errorf("health = %+v, want delayed by 3 seconds", health)
	}
	m.disconnected(errMissedUpdates)
	if health := m.health(); health.Status != types.FeedOffline || health.MissedUpdates != 1 {
		t.Errorf("health = %+v, want offline with 1 missed update", health)
	}
}
