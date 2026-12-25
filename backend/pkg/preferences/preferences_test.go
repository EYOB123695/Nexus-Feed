package preferences

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"nexus-feed/backend/pkg/auth"
	"nexus-feed/backend/pkg/database/dbtest"
	"nexus-feed/backend/pkg/engine"
)

var symbols = []string{"BTC-USDT", "ETH-USDT"}

func TestCheck(t *testing.T) {
	s := New(nil, symbols, engine.TakerFees{"binance": 0.001, "coinbase": 0.006})
	if s.defaults.FeesBps != (FeesBps{10, 60}) {
		t.Errorf("default fees = %+v, want 10 and 60", s.defaults.FeesBps)
	}
	valid := func(change func(*Preferences)) bool {
		p := Preferences{Watchlist: []string{"ETH-USDT"}, LastSymbol: "BTC-USDT", FeesBps: FeesBps{0, 1000}}
		change(&p)
		return s.check(p) == ""
	}
	if !valid(func(*Preferences) {}) || !valid(func(p *Preferences) { p.Watchlist = []string{} }) {
		t.Error("rejected valid preferences")
	}
	for name, change := range map[string]func(*Preferences){
		"missing watchlist": func(p *Preferences) { p.Watchlist = nil },
		"unknown symbol":    func(p *Preferences) { p.Watchlist = []string{"DOGE"} },
		"repeated symbol":   func(p *Preferences) { p.Watchlist = []string{"BTC-USDT", "BTC-USDT"} },
		"unknown last":      func(p *Preferences) { p.LastSymbol = "" },
		"negative fee":      func(p *Preferences) { p.FeesBps.Binance = -1 },
		"huge fee":          func(p *Preferences) { p.FeesBps.Coinbase = 1001 },
	} {
		if valid(change) {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestSaveAndLoadPerUser(t *testing.T) {
	db := dbtest.Open(t)
	s := New(db, symbols, engine.TakerFees{"binance": 0.001, "coinbase": 0.006})
	newUser := func() (user auth.User) {
		if err := db.QueryRow(t.Context(), `INSERT INTO users (email, password_hash) VALUES ($1, '') RETURNING id`,
			strings.ToLower(rand.Text())+"@example.com").Scan(&user.ID); err != nil {
			t.Fatal(err)
		}
		return user
	}
	ann, ben := newUser(), newUser()

	want := Preferences{Watchlist: []string{"ETH-USDT"}, LastSymbol: "ETH-USDT", FeesBps: FeesBps{7.5, 40}}
	body, _ := json.Marshal(want)
	for range 2 { // The second save must update, not fail.
		w := httptest.NewRecorder()
		s.Put(w, httptest.NewRequest("PUT", "/", strings.NewReader(string(body))), ann)
		if w.Code != http.StatusOK {
			t.Fatalf("save = %d %s", w.Code, w.Body)
		}
	}
	if got, err := s.Load(t.Context(), ann.ID); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("saved = %+v, %v, want %+v", got, err, want)
	}
	if got, err := s.Load(t.Context(), ben.ID); err != nil || !reflect.DeepEqual(got, s.defaults) {
		t.Errorf("another user = %+v, %v, want the defaults", got, err)
	}
}
