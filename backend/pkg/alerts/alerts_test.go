package alerts

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nexus-feed/backend/pkg/auth"
	"nexus-feed/backend/pkg/database"
	"nexus-feed/backend/pkg/database/dbtest"
	"nexus-feed/backend/pkg/engine"
	"nexus-feed/backend/pkg/preferences"
	"nexus-feed/backend/pkg/types"
)

var (
	symbols = []string{"BTC-USDT", "ETH-USDT"}
	noFees  = engine.TakerFees{"binance": 0, "coinbase": 0}
)

func book(symbol string, mid float64) types.ConsolidatedBook {
	return types.ConsolidatedBook{Symbol: symbol, MidPrice: mid}
}

func TestPriceAlertsTriggerOnce(t *testing.T) {
	w := newWatcher()
	w.add(rule{id: 1, symbol: "BTC-USDT", kind: PriceAbove, threshold: 100}, nil)
	w.add(rule{id: 2, symbol: "BTC-USDT", kind: PriceBelow, threshold: 50}, nil)

	w.check(book("BTC-USDT", 75))
	w.check(book("ETH-USDT", 500)) // Another market.
	w.check(book("BTC-USDT", 0))   // No price, which is not the same as a low price.
	if len(w.triggers) != 0 {
		t.Fatalf("%d alerts triggered too early", len(w.triggers))
	}
	for range 3 {
		w.check(book("BTC-USDT", 100))
	}
	if len(w.triggers) != 1 {
		t.Fatalf("triggered %d times, want once", len(w.triggers))
	}
	if got := <-w.triggers; got.id != 1 || got.value != 100 {
		t.Errorf("trigger = %+v, want alert 1 at 100", got)
	}
	w.remove(2)
	w.check(book("BTC-USDT", 10))
	if len(w.triggers) != 0 {
		t.Error("a removed alert triggered")
	}
}

func TestProfitAlertUsesTheUsersFees(t *testing.T) {
	w := newWatcher()
	w.add(rule{id: 1, userID: 7, symbol: "BTC-USDT", kind: ProfitAbove, threshold: 0.5}, engine.TakerFees{"binance": 0.01})
	crossed := types.ConsolidatedBook{Symbol: "BTC-USDT", Quotes: []types.ExchangeQuote{
		{Exchange: "binance", AskPrice: 100, AskQuantity: 1},
		{Exchange: "coinbase", BidPrice: 101, BidQuantity: 1},
	}}
	w.check(crossed) // 1% gap, all lost to the fee.
	if len(w.triggers) != 0 {
		t.Fatal("ignored the user's fees")
	}
	w.setFees(7, noFees)
	w.check(crossed)
	if len(w.triggers) != 1 {
		t.Error("did not use the new fees")
	}
}

func TestFullQueueKeepsTheAlert(t *testing.T) {
	w := newWatcher()
	w.triggers = make(chan trigger, 1)
	w.add(rule{id: 1, symbol: "BTC-USDT", kind: PriceAbove, threshold: 1}, nil)
	w.add(rule{id: 2, symbol: "BTC-USDT", kind: PriceAbove, threshold: 1}, nil)
	w.check(book("BTC-USDT", 5))
	first := <-w.triggers
	w.check(book("BTC-USDT", 5))
	if second := <-w.triggers; first.id == second.id {
		t.Error("the second alert was lost")
	}
}

func newService(db *database.DB) *Service {
	return New(db, symbols, preferences.New(db, symbols, noFees))
}

func newUser(t *testing.T, db *database.DB) (user auth.User) {
	t.Helper()
	if err := db.QueryRow(t.Context(), `INSERT INTO users (email, password_hash) VALUES ($1, '') RETURNING id`,
		strings.ToLower(rand.Text())+"@example.com").Scan(&user.ID); err != nil {
		t.Fatal(err)
	}
	return user
}

func create(s *Service, user auth.User, body string) (int, Alert) {
	w := httptest.NewRecorder()
	s.Create(w, httptest.NewRequest("POST", "/", strings.NewReader(body)), user)
	var alert Alert
	json.Unmarshal(w.Body.Bytes(), &alert)
	return w.Code, alert
}

func list(t *testing.T, s *Service, user auth.User) (alerts []Alert) {
	t.Helper()
	w := httptest.NewRecorder()
	s.List(w, httptest.NewRequest("GET", "/", nil), user)
	if err := json.Unmarshal(w.Body.Bytes(), &alerts); err != nil || alerts == nil {
		t.Fatalf("list = %d %s", w.Code, w.Body)
	}
	return alerts
}

func TestAlertSurvivesRestartAndIsSaved(t *testing.T) {
	db := dbtest.Open(t)
	ann, ben := newUser(t, db), newUser(t, db)
	if alerts := list(t, newService(db), ann); len(alerts) != 0 {
		t.Fatalf("new user has %d alerts", len(alerts))
	}
	status, alert := create(newService(db), ann, `{"symbol":"BTC-USDT","kind":"price_above","threshold":100}`)
	if status != http.StatusCreated {
		t.Fatalf("create = %d", status)
	}

	restarted := newService(db)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); restarted.Run(ctx) }()
	defer func() { cancel(); <-done }()

	var alerts []Alert
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		restarted.Check(book("BTC-USDT", 123))
		if alerts = list(t, restarted, ann); alerts[0].TriggeredAt != nil {
			break
		}
	}
	if len(alerts) != 1 || alerts[0].ID != alert.ID || alerts[0].TriggeredValue == nil || *alerts[0].TriggeredValue != 123 {
		t.Errorf("alerts = %+v, want one triggered at 123", alerts)
	}
	if others := list(t, restarted, ben); len(others) != 0 {
		t.Errorf("another user sees %d alerts", len(others))
	}
}

func TestDeleteOnlyOwnAlerts(t *testing.T) {
	db := dbtest.Open(t)
	s := newService(db)
	ann, ben := newUser(t, db), newUser(t, db)
	_, alert := create(s, ann, `{"symbol":"BTC-USDT","kind":"price_above","threshold":100}`)

	remove := func(user auth.User) {
		r := httptest.NewRequest("DELETE", "/", nil)
		r.SetPathValue("id", fmt.Sprint(alert.ID))
		s.Delete(httptest.NewRecorder(), r, user)
	}
	remove(ben)
	if len(list(t, s, ann)) != 1 || len(s.watcher.rules["BTC-USDT"]) != 1 {
		t.Error("a user removed someone else's alert")
	}
	remove(ann)
	if len(list(t, s, ann)) != 0 || len(s.watcher.rules["BTC-USDT"]) != 0 {
		t.Error("the owner could not remove the alert")
	}
}

func TestCreateLimits(t *testing.T) {
	db := dbtest.Open(t)
	s, user := newService(db), newUser(t, db)
	for _, body := range []string{
		`{"symbol":"DOGE","kind":"price_above","threshold":1}`,
		`{"symbol":"BTC-USDT","kind":"other","threshold":1}`,
		`{"symbol":"BTC-USDT","kind":"price_below","threshold":0}`,
		`{"symbol":"BTC-USDT","kind":"profit_above","threshold":101}`,
	} {
		if status, _ := create(s, user, body); status != http.StatusUnprocessableEntity {
			t.Errorf("%s = %d, want 422", body, status)
		}
	}
	valid := `{"symbol":"BTC-USDT","kind":"profit_above","threshold":-0.5}`
	for i := range maxWaiting {
		if status, _ := create(s, user, valid); status != http.StatusCreated {
			t.Fatalf("alert %d = %d, want 201", i+1, status)
		}
	}
	if status, _ := create(s, user, valid); status != http.StatusConflict {
		t.Errorf("alert %d = %d, want 409", maxWaiting+1, status)
	}
}
