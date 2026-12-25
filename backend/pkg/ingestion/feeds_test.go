package ingestion

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"nexus-feed/backend/pkg/engine"
	"nexus-feed/backend/pkg/types"
)

// fakeExchange serves a WebSocket that runs script for every connection, counted from 1.
func fakeExchange(t *testing.T, script func(conn *websocket.Conn, connection int32)) (url string) {
	t.Helper()
	var connections atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		script(conn, connections.Add(1))
		for err == nil { // Stay open until the adapter leaves.
			_, _, err = conn.ReadMessage()
		}
	}))
	t.Cleanup(server.Close)
	return "ws" + strings.TrimPrefix(server.URL, "http")
}

func startEngine(t *testing.T) (context.Context, *engine.Dispatcher) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	dispatcher := engine.NewDispatcher(1024, nil, nil)
	go dispatcher.Start(ctx)
	return ctx, dispatcher
}

// waitForBids waits until the book's bids are exactly want, as price and quantity pairs.
func waitForBids(t *testing.T, dispatcher *engine.Dispatcher, want ...[2]float64) {
	t.Helper()
	var got []types.PriceLevel
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		book, exists := dispatcher.GetBook("BTC-USDT")
		if !exists {
			continue
		}
		got = book.GetSnapshot(50).Bids
		if len(got) != len(want) {
			continue
		}
		matches := true
		for i, level := range got {
			matches = matches && level.Price == want[i][0] && level.Quantity == want[i][1]
		}
		if matches {
			return
		}
	}
	t.Fatalf("bids = %+v, want %v", got, want)
}

func depthEvent(first, last int64, price, quantity string) binanceDepthEvent {
	return binanceDepthEvent{Symbol: "BTCUSDT", FirstID: first, LastID: last, Bids: [][2]string{{price, quantity}}}
}

func TestBinanceRecoversFromLostMessage(t *testing.T) {
	ctx, dispatcher := startEngine(t)
	goOn := make(chan struct{})

	var snapshots atomic.Int32
	rest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("symbol") != "BTCUSDT" {
			t.Errorf("snapshot requested for %q", r.URL.Query().Get("symbol"))
		}
		if snapshots.Add(1) == 1 {
			w.Write([]byte(`{"lastUpdateId":10,"bids":[["100","1"],["99","1"]],"asks":[]}`))
		} else {
			w.Write([]byte(`{"lastUpdateId":50,"bids":[["200","5"]],"asks":[]}`))
		}
	}))
	t.Cleanup(rest.Close)

	stream := fakeExchange(t, func(conn *websocket.Conn, connection int32) {
		send := func(event binanceDepthEvent) {
			conn.WriteJSON(map[string]any{"stream": "btcusdt@depth@100ms", "data": event})
		}
		if connection > 1 {
			for i := int64(51); i < 60; i++ {
				send(depthEvent(i, i, "201", "2"))
				time.Sleep(20 * time.Millisecond)
			}
			return
		}
		send(depthEvent(8, 9, "98", "7"))    // Older than the snapshot, so ignored.
		send(depthEvent(10, 11, "100", "0")) // Overlaps the snapshot, so applied.
		time.Sleep(100 * time.Millisecond)   // The snapshot finishes loading.
		send(depthEvent(12, 13, "99", "3"))
		<-goOn
		send(depthEvent(15, 16, "98", "4")) // Number 14 is lost.
	})

	adapter := NewBinanceAdapter([]string{"BTC-USDT"}, dispatcher, func(types.Trade) {})
	adapter.streamURL, adapter.restURL = stream, rest.URL
	go adapter.Start(ctx)

	waitForBids(t, dispatcher, [2]float64{99, 3})
	close(goOn)
	waitForBids(t, dispatcher) // The untrusted book is removed first.
	waitForBids(t, dispatcher, [2]float64{201, 2}, [2]float64{200, 5})
}

func TestBinanceRejectsSnapshotOlderThanEvents(t *testing.T) {
	ctx, dispatcher := startEngine(t)
	market := &binanceMarket{symbol: "BTC-USDT", dispatcher: dispatcher}
	market.pending = []binanceDepthEvent{depthEvent(20, 21, "100", "1")}
	err := market.finishLoading(ctx, binanceSnapshotResult{snapshot: binanceSnapshot{LastID: 10}})
	if !errors.Is(err, errMissedUpdates) {
		t.Errorf("error = %v, want errMissedUpdates", err)
	}
}

func TestBinanceReloadsOldBookWithoutHidingIt(t *testing.T) {
	ctx, dispatcher := startEngine(t)
	release := make(chan struct{})
	market := &binanceMarket{
		symbol: "BTC-USDT", dispatcher: dispatcher, lastID: 1,
		loadedAt: time.Now().Add(-binanceSnapshotMaxAge),
		fetchSnapshot: func(context.Context) (binanceSnapshot, error) {
			<-release
			return binanceSnapshot{LastID: 2, Bids: [][2]string{{"100", "1"}, {"50", "9"}}}, nil
		},
	}
	if err := market.handle(ctx, depthEvent(2, 2, "100", "1"), time.Now()); err != nil {
		t.Fatal(err)
	}
	waitForBids(t, dispatcher, [2]float64{100, 1})

	market.handle(ctx, depthEvent(3, 3, "99", "2"), time.Now())
	close(release)
	result := <-market.loading
	if err := market.finishLoading(ctx, result); err != nil {
		t.Fatal(err)
	}
	// Event 3 arrived during the reload and must survive it.
	waitForBids(t, dispatcher, [2]float64{100, 1}, [2]float64{99, 2}, [2]float64{50, 9})
}

func coinbaseLevels(sequence int64, kind, side, price, quantity string) coinbaseMessage {
	return coinbaseMessage{Channel: "l2_data", SequenceNum: sequence, Events: []coinbaseEvent{{
		Type: kind, ProductID: "BTC-USD",
		Updates: []coinbaseLevelUpdate{{Side: side, Price: price, Quantity: quantity}},
	}}}
}

func TestCoinbaseRecoversFromLostMessage(t *testing.T) {
	ctx, dispatcher := startEngine(t)
	goOn := make(chan struct{})

	stream := fakeExchange(t, func(conn *websocket.Conn, connection int32) {
		var subscription coinbaseSubscription
		conn.ReadJSON(&subscription)
		conn.ReadJSON(&subscription)

		price := "100"
		if connection > 1 {
			price = "300"
		}
		conn.WriteJSON(coinbaseLevels(0, "snapshot", "bid", price, "1"))
		// One USDT costs $0.5 to buy, so a $100 bid is worth 200 USDT.
		conn.WriteJSON(coinbaseMessage{Channel: "ticker", SequenceNum: 1, Events: []coinbaseEvent{{
			Type: "snapshot", Tickers: []coinbaseTicker{{ProductID: usdtProductID, BestBid: "0.4", BestAsk: "0.5"}},
		}}})
		if connection > 1 {
			return
		}
		<-goOn
		conn.WriteJSON(coinbaseLevels(3, "update", "bid", "101", "1")) // Number 2 is lost.
	})

	adapter := NewCoinbaseAdapter([]string{"BTC-USDT"}, dispatcher, func(types.Trade) {})
	adapter.streamURL = stream
	go adapter.Start(ctx)

	waitForBids(t, dispatcher, [2]float64{200, 1})
	close(goOn)
	waitForBids(t, dispatcher) // The untrusted book is removed first.
	waitForBids(t, dispatcher, [2]float64{600, 1})
}

func TestUSDToUSDT(t *testing.T) {
	rate, err := usdToUSDT(coinbaseTicker{BestBid: "0.5", BestAsk: "0.8"})
	if err != nil || rate.Bid != 1.25 || rate.Ask != 2 {
		t.Errorf("rate = %+v, %v, want 1.25 and 2", rate, err)
	}
	for _, bad := range []string{"", "0", "-1", "x"} {
		if _, err := usdToUSDT(coinbaseTicker{BestBid: bad, BestAsk: "1"}); err == nil {
			t.Errorf("accepted the rate %q", bad)
		}
	}
}

func TestParseLevel(t *testing.T) {
	if level, err := parseLevel("100.5", "0"); err != nil || level != (types.Level{Price: 100.5}) {
		t.Errorf("level = %+v, %v: a zero quantity means removal and must be kept", level, err)
	}
	for _, bad := range [][2]string{{"abc", "1"}, {"1", ""}} {
		if _, err := parseLevel(bad[0], bad[1]); err == nil {
			t.Errorf("accepted %v", bad)
		}
	}
}

func TestReconnectWaitsLongerEachTime(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer cancel()
	attempts := 0
	runWithReconnect(ctx, "Test", newFeedMonitor("test"), func(context.Context) error { attempts++; return errors.New("down") })
	if attempts != 2 { // At 0 and 1 seconds. The third would be at 3 seconds.
		t.Errorf("attempts = %d, want 2", attempts)
	}
}

func TestTradesUseTheTakerSide(t *testing.T) {
	var got []types.Trade
	collect := func(trade types.Trade) { got = append(got, trade) }

	binance := NewBinanceAdapter([]string{"BTC-USDT"}, nil, collect)
	markets := map[string]*binanceMarket{"BTCUSDT": {symbol: "BTC-USDT"}}
	// Go matches JSON names without case, so "M" must not overwrite "m".
	if err := binance.handleTrade([]byte(`{"s":"BTCUSDT","a":7,"p":"100","q":"2","T":5,"m":false,"M":true}`), markets); err != nil {
		t.Fatal(err)
	}

	coinbase := NewCoinbaseAdapter([]string{"BTC-USDT"}, nil, collect)
	trade := coinbaseTrade{ID: "9", ProductID: "BTC-USD", Price: "100", Size: "3", Time: time.UnixMilli(6), MakerSide: "BUY"}
	coinbase.handleTrade(trade) // Ignored while the USDT rate is unknown.
	coinbase.rate = types.Rate{Bid: 1, Ask: 3}
	if err := coinbase.handleTrade(trade); err != nil {
		t.Fatal(err)
	}

	want := []types.Trade{
		{ID: "7", Exchange: "binance", Symbol: "BTC-USDT", Side: types.Buy, Price: 100, Quantity: 2, TimeMillis: 5},
		{ID: "9", Exchange: "coinbase", Symbol: "BTC-USDT", Side: types.Sell, Price: 200, Quantity: 3, TimeMillis: 6},
	}
	if !slices.Equal(got, want) {
		t.Errorf("trades = %+v, want %+v", got, want)
	}
}
