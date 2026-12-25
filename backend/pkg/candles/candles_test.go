package candles

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
)

func TestServesCandlesAndSharesRequests(t *testing.T) {
	var requests atomic.Int32
	binance := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if q := r.URL.Query(); q.Get("symbol") != "BTCUSDT" || q.Get("interval") != "5m" {
			t.Errorf("asked Binance for %s", r.URL.RawQuery)
		}
		w.Write([]byte(`[[60000,"1.5","3","1","2","10",119999,"0",1,"0","0","0"]]`))
	}))
	defer binance.Close()
	s := New([]string{"BTC-USDT"})
	s.restURL = binance.URL

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			w := httptest.NewRecorder()
			s.ServeHTTP(w, httptest.NewRequest("GET", "/api/candles?symbol=BTC-USDT&interval=5m", nil))
			var got History
			json.Unmarshal(w.Body.Bytes(), &got)
			want := Candle{Time: 60, Open: 1.5, High: 3, Low: 1, Close: 2, Volume: 10}
			if len(got.Candles) != 1 || got.Candles[0] != want || got.AsOfMillis == 0 {
				t.Errorf("history = %+v, want %+v", got, want)
			}
		})
	}
	wg.Wait()
	if n := requests.Load(); n != 1 {
		t.Errorf("10 viewers caused %d requests, want 1", n)
	}
}

func TestRejectsUnknownInputAndHidesFailures(t *testing.T) {
	binance := httptest.NewServer(http.NotFoundHandler())
	defer binance.Close()
	s := New([]string{"BTC-USDT"})
	s.restURL = binance.URL
	for query, want := range map[string]int{
		"symbol=BTC-USDT&interval=2m": http.StatusBadRequest,
		"symbol=DOGE&interval=1m":     http.StatusBadRequest,
		"symbol=BTC-USDT&interval=1m": http.StatusBadGateway,
	} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/api/candles?"+query, nil))
		if w.Code != want {
			t.Errorf("%s = %d, want %d", query, w.Code, want)
		}
	}
}
