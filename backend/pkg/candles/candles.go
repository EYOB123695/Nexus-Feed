// Package candles serves price history from Binance.
package candles

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"nexus-feed/backend/pkg/web"
)

const (
	binanceRestURL = "https://data-api.binance.vision"
	candleLimit    = 300
	// cacheFor keeps many viewers from causing many requests to Binance.
	cacheFor     = 5 * time.Second
	fetchTimeout = 10 * time.Second
)

var intervals = []string{"1m", "5m", "15m", "1h", "1d"}

type Candle struct {
	Time   int64   `json:"time"` // Start, in Unix seconds.
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume float64 `json:"volume"`
}

// History includes every trade up to AsOfMillis. Clients add newer trades themselves.
type History struct {
	AsOfMillis int64    `json:"as_of_millis"`
	Candles    []Candle `json:"candles"`
}

type cacheEntry struct {
	mu        sync.Mutex // Held while fetching, so waiting requests share one result.
	fetchedAt time.Time
	history   History
}

// Service serves GET /api/candles?symbol=BTC-USDT&interval=1m.
type Service struct {
	restURL string
	client  *http.Client
	cache   map[string]*cacheEntry // One entry per valid symbol and interval, never changed.
}

func New(symbols []string) *Service {
	cache := make(map[string]*cacheEntry)
	for _, symbol := range symbols {
		for _, interval := range intervals {
			cache[cacheKey(symbol, interval)] = &cacheEntry{}
		}
	}
	return &Service{restURL: binanceRestURL, client: &http.Client{Timeout: fetchTimeout}, cache: cache}
}

func cacheKey(symbol, interval string) string { return symbol + " " + interval }

func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	symbol, interval := r.URL.Query().Get("symbol"), r.URL.Query().Get("interval")
	entry, known := s.cache[cacheKey(symbol, interval)]
	if !known {
		web.Error(w, http.StatusBadRequest, "Unknown market or interval.")
		return
	}

	entry.mu.Lock()
	defer entry.mu.Unlock()
	if time.Since(entry.fetchedAt) >= cacheFor {
		// Not tied to this request, because others may be waiting for the same result.
		history, err := s.fetch(context.WithoutCancel(r.Context()), symbol, interval)
		if err != nil {
			log.Printf("[Candles] Could not load %s %s: %v", symbol, interval, err)
			web.Error(w, http.StatusBadGateway, "Price history is not available right now.")
			return
		}
		entry.history, entry.fetchedAt = history, time.Now()
	}
	web.JSON(w, http.StatusOK, entry.history)
}

func (s *Service) fetch(ctx context.Context, symbol, interval string) (History, error) {
	url := fmt.Sprintf("%s/api/v3/klines?symbol=%s&interval=%s&limit=%d",
		s.restURL, strings.ReplaceAll(symbol, "-", ""), interval, candleLimit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return History{}, err
	}
	asOf := time.Now().UnixMilli()
	res, err := s.client.Do(req)
	if err != nil {
		return History{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return History{}, fmt.Errorf("Binance answered %s", res.Status)
	}

	var rows [][]any
	if err := json.NewDecoder(res.Body).Decode(&rows); err != nil {
		return History{}, err
	}
	history := History{AsOfMillis: asOf, Candles: make([]Candle, len(rows))}
	for i, row := range rows {
		if history.Candles[i], err = parseCandle(row); err != nil {
			return History{}, err
		}
	}
	return history, nil
}

// parseCandle reads [start in ms, open, high, low, close, volume, ...], with prices as text.
func parseCandle(row []any) (Candle, error) {
	if len(row) < 6 {
		return Candle{}, fmt.Errorf("candle has %d fields", len(row))
	}
	start, ok := row[0].(float64)
	if !ok {
		return Candle{}, fmt.Errorf("bad candle start %v", row[0])
	}
	var values [5]float64
	for i, field := range row[1:6] {
		text, _ := field.(string)
		value, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return Candle{}, err
		}
		values[i] = value
	}
	return Candle{
		Time: int64(start) / 1000,
		Open: values[0], High: values[1], Low: values[2], Close: values[3], Volume: values[4],
	}, nil
}
