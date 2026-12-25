package alerts

import (
	"sync"
	"time"

	"nexus-feed/backend/pkg/engine"
	"nexus-feed/backend/pkg/types"
)

// Kind says what an alert compares with its threshold.
type Kind string

const (
	PriceAbove  Kind = "price_above"
	PriceBelow  Kind = "price_below"
	ProfitAbove Kind = "profit_above" // Best trade between exchanges, in percent after the user's fees.
)

// rule is a waiting alert.
type rule struct {
	id        int64
	userID    int64
	symbol    string
	kind      Kind
	threshold float64
}

// trigger is an alert whose condition came true.
type trigger struct {
	id    int64
	value float64
	at    time.Time
}

// watcher keeps the waiting alerts in memory, so checking a price never waits for the database.
type watcher struct {
	triggers chan trigger

	mu    sync.Mutex
	rules map[string]map[int64]rule // By symbol, then ID.
	fees  map[int64]engine.TakerFees
}

func newWatcher() *watcher {
	return &watcher{
		triggers: make(chan trigger, 1024),
		rules:    make(map[string]map[int64]rule),
		fees:     make(map[int64]engine.TakerFees),
	}
}

func (w *watcher) add(r rule, fees engine.TakerFees) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.rules[r.symbol] == nil {
		w.rules[r.symbol] = make(map[int64]rule)
	}
	w.rules[r.symbol][r.id] = r
	w.fees[r.userID] = fees
}

func (w *watcher) remove(id int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, rules := range w.rules {
		delete(rules, id)
	}
}

func (w *watcher) setFees(userID int64, fees engine.TakerFees) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.fees[userID] = fees
}

// check triggers every alert whose condition the book meets. Each alert triggers once.
func (w *watcher) check(book types.ConsolidatedBook) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for id, r := range w.rules[book.Symbol] {
		value, met := r.evaluate(book, w.fees[r.userID])
		if !met {
			continue
		}
		select {
		case w.triggers <- trigger{id: id, value: value, at: time.Now()}:
			delete(w.rules[book.Symbol], id)
		default: // The queue is full, so the next update tries again.
		}
	}
}

func (r rule) evaluate(book types.ConsolidatedBook, fees engine.TakerFees) (value float64, met bool) {
	switch r.kind {
	case PriceAbove:
		return book.MidPrice, book.MidPrice > 0 && book.MidPrice >= r.threshold
	case PriceBelow:
		return book.MidPrice, book.MidPrice > 0 && book.MidPrice <= r.threshold
	case ProfitAbove:
		if route := engine.BestRoute(book.Quotes, fees); route != nil {
			return route.ProfitPct, route.ProfitPct >= r.threshold
		}
	}
	return 0, false
}
