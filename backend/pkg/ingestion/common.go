package ingestion

import (
	"context"
	"strconv"
	"time"

	"nexus-feed/backend/pkg/engine"
	"nexus-feed/backend/pkg/types"
)

// parseTopLevel converts an exchange's best price and size into book levels.
// An exchange reports an empty side as zero, which becomes no levels.
func parseTopLevel(price, quantity string) ([]types.Level, error) {
	p, err := strconv.ParseFloat(price, 64)
	if err != nil {
		return nil, err
	}
	q, err := strconv.ParseFloat(quantity, 64)
	if err != nil {
		return nil, err
	}
	if p <= 0 || q <= 0 {
		return nil, nil
	}
	return []types.Level{{Price: p, Quantity: q}}, nil
}

// clearBooks removes all of an exchange's prices by sending an empty snapshot per symbol.
// It blocks when the queue is full because losing one of these would leave stale prices behind.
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
