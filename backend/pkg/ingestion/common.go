package ingestion

import (
	"context"
	"errors"
	"log"
	"strconv"
	"time"

	"nexus-feed/backend/pkg/engine"
	"nexus-feed/backend/pkg/types"
)

const (
	minReconnectDelay = time.Second
	maxReconnectDelay = time.Minute
	// stableConnection is how long a connection must last before the delay starts over.
	stableConnection = time.Minute
)

// TradeHandler receives every completed trade.
type TradeHandler func(types.Trade)

// errMissedUpdates means the exchange's messages skipped a number, so the book can no longer be
// trusted. Reconnecting removes the book and loads a new one.
var errMissedUpdates = errors.New("missed updates")

// runWithReconnect calls stream until ctx is canceled. The delay doubles while connections keep
// failing, so an exchange that rejects us is not flooded with requests.
func runWithReconnect(ctx context.Context, name string, monitor *feedMonitor, stream func(context.Context) error) {
	delay := minReconnectDelay
	for {
		log.Printf("[%s] Connecting to live WebSocket feed...", name)
		startedAt := time.Now()
		err := stream(ctx)
		if ctx.Err() != nil {
			log.Printf("[%s] Ingestion stopped by context cancellation.", name)
			return
		}
		monitor.disconnected(err)
		if time.Since(startedAt) >= stableConnection {
			delay = minReconnectDelay
		}
		log.Printf("[%s] Connection lost: %v. Reconnecting in %v...", name, err, delay)

		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		delay = min(delay*2, maxReconnectDelay)
	}
}

// parseLevel converts an exchange's price and quantity text into a book level.
func parseLevel(price, quantity string) (types.Level, error) {
	p, err := strconv.ParseFloat(price, 64)
	if err != nil {
		return types.Level{}, err
	}
	q, err := strconv.ParseFloat(quantity, 64)
	if err != nil {
		return types.Level{}, err
	}
	return types.Level{Price: p, Quantity: q}, nil
}

// clearBooks removes all of an exchange's prices by sending an empty snapshot per symbol.
func clearBooks(ctx context.Context, dispatcher *engine.Dispatcher, exchange string, symbols []string) {
	for _, symbol := range symbols {
		err := dispatcher.SubmitBlocking(ctx, types.BookUpdate{
			Kind:      types.UpdateSnapshot,
			Exchange:  exchange,
			Symbol:    symbol,
			Timestamp: time.Now(),
		})
		if err != nil {
			return
		}
	}
}
