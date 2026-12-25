package stream

import (
	"slices"
	"sync"

	"nexus-feed/backend/pkg/types"
)

const tradeLogSize = 60

// tradeLog remembers the latest trades of each market.
type tradeLog struct {
	mu       sync.RWMutex
	bySymbol map[string][]types.Trade
}

func (l *tradeLog) add(trades map[string][]types.Trade) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.bySymbol == nil {
		l.bySymbol = make(map[string][]types.Trade)
	}
	for symbol, added := range trades {
		all := append(l.bySymbol[symbol], added...)
		l.bySymbol[symbol] = slices.Clone(all[max(0, len(all)-tradeLogSize):])
	}
}

func (l *tradeLog) recent(symbol string) []types.Trade {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return append([]types.Trade{}, l.bySymbol[symbol]...)
}
