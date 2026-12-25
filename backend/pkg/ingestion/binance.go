package ingestion

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"nexus-feed/backend/pkg/engine"
	"nexus-feed/backend/pkg/types"
)

const (
	binanceStreamURL = "wss://data-stream.binance.vision"
	binanceRestURL   = "https://data-api.binance.vision"
	// binanceSnapshotLevels is the most levels per side that Binance returns.
	binanceSnapshotLevels = 5000
)

type binanceCombinedEvent struct {
	Data binanceDepthEvent `json:"data"`
}

// BinanceAdapter manages a live WebSocket connection to Binance's public depth feed.
type BinanceAdapter struct {
	symbols    []string
	dispatcher *engine.Dispatcher
	monitor    *feedMonitor
	streamURL  string
	restURL    string
	httpClient *http.Client
}

// NewBinanceAdapter constructs and initializes a new BinanceAdapter instance.
func NewBinanceAdapter(symbols []string, dispatcher *engine.Dispatcher) *BinanceAdapter {
	return &BinanceAdapter{
		symbols:    symbols,
		dispatcher: dispatcher,
		monitor:    newFeedMonitor("binance"),
		streamURL:  binanceStreamURL,
		restURL:    binanceRestURL,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

// Start runs the ingestion loop in a continuous auto-reconnecting cycle until context is canceled.
func (b *BinanceAdapter) Start(ctx context.Context) {
	runWithReconnect(ctx, "Binance", b.monitor, b.connectAndStream)
}

// Health returns the state of the connection. Its latency fields are left empty.
func (b *BinanceAdapter) Health() types.FeedHealth {
	return b.monitor.health()
}

// connectAndStream keeps every symbol's book up to date until the connection fails or misses an update.
func (b *BinanceAdapter) connectAndStream(ctx context.Context) error {
	markets := make(map[string]*binanceMarket, len(b.symbols))
	streamNames := make([]string, 0, len(b.symbols))
	for _, symbol := range b.symbols {
		binanceSymbol := strings.ReplaceAll(symbol, "-", "")
		streamNames = append(streamNames, strings.ToLower(binanceSymbol)+"@depth@100ms")
		markets[binanceSymbol] = &binanceMarket{
			symbol:     symbol,
			dispatcher: b.dispatcher,
			fetchSnapshot: func(ctx context.Context) (binanceSnapshot, error) {
				return b.fetchSnapshot(ctx, binanceSymbol)
			},
		}
	}

	url := fmt.Sprintf("%s/stream?streams=%s", b.streamURL, strings.Join(streamNames, "/"))
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, url, nil)
	if err != nil {
		return fmt.Errorf("failed to dial Binance: %w", err)
	}
	defer conn.Close()
	// Quotes from a dropped connection are no longer valid, so remove them until we reconnect.
	defer clearBooks(ctx, b.dispatcher, "binance", b.symbols)

	// Stops snapshot requests that are still running when this connection ends.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	log.Printf("[Binance] Connected successfully. Streaming symbols: %v", b.symbols)

	for ctx.Err() == nil {
		rawMsg, receivedAt, err := b.monitor.read(conn)
		if err != nil {
			return err
		}

		var event binanceCombinedEvent
		if err := json.Unmarshal(rawMsg, &event); err != nil {
			return fmt.Errorf("unreadable message: %w", err)
		}
		market, known := markets[event.Data.Symbol]
		if !known {
			continue
		}
		if err := market.handle(ctx, event.Data, receivedAt); err != nil {
			return fmt.Errorf("%s: %w", market.symbol, err)
		}
	}
	return ctx.Err()
}

func (b *BinanceAdapter) fetchSnapshot(ctx context.Context, binanceSymbol string) (binanceSnapshot, error) {
	url := fmt.Sprintf("%s/api/v3/depth?symbol=%s&limit=%d", b.restURL, binanceSymbol, binanceSnapshotLevels)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return binanceSnapshot{}, err
	}
	res, err := b.httpClient.Do(req)
	if err != nil {
		return binanceSnapshot{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return binanceSnapshot{}, fmt.Errorf("Binance answered %s", res.Status)
	}

	var snapshot binanceSnapshot
	err = json.NewDecoder(res.Body).Decode(&snapshot)
	return snapshot, err
}
