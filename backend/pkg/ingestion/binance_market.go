package ingestion

import (
	"context"
	"fmt"
	"time"

	"nexus-feed/backend/pkg/engine"
	"nexus-feed/backend/pkg/types"
)

// binanceSnapshotMaxAge is how often a book is reloaded. Snapshots stop at 5000 levels, so orders
// further away are unknown until the price moves near them and a new snapshot is loaded.
const binanceSnapshotMaxAge = 10 * time.Minute

// binanceDepthEvent lists the levels changed by the updates numbered FirstID to LastID.
type binanceDepthEvent struct {
	Symbol  string      `json:"s"`
	FirstID int64       `json:"U"`
	LastID  int64       `json:"u"`
	Bids    [][2]string `json:"b"`
	Asks    [][2]string `json:"a"`
}

// binanceSnapshot is a full book that includes every update up to LastID.
type binanceSnapshot struct {
	LastID int64       `json:"lastUpdateId"`
	Bids   [][2]string `json:"bids"`
	Asks   [][2]string `json:"asks"`
}

type binanceSnapshotResult struct {
	snapshot binanceSnapshot
	err      error
}

// binanceMarket combines snapshots and numbered events into one correct book.
// Events that arrive while a snapshot loads are kept and applied on top of it.
type binanceMarket struct {
	symbol        string
	dispatcher    *engine.Dispatcher
	fetchSnapshot func(context.Context) (binanceSnapshot, error)

	loadedAt time.Time // Zero until the first snapshot is applied.
	lastID   int64
	loading  chan binanceSnapshotResult // Nil when no snapshot is loading.
	pending  []binanceDepthEvent
}

// handle processes the next event. It returns errMissedUpdates when an earlier one was lost.
func (m *binanceMarket) handle(ctx context.Context, event binanceDepthEvent, receivedAt time.Time) error {
	select {
	case result := <-m.loading:
		if err := m.finishLoading(ctx, result); err != nil {
			return err
		}
	default:
	}

	if m.loading == nil && time.Since(m.loadedAt) >= binanceSnapshotMaxAge {
		m.startLoading(ctx)
	}
	if m.loading != nil {
		m.pending = append(m.pending, event)
	}
	if m.loadedAt.IsZero() {
		return nil
	}
	return m.apply(ctx, event, receivedAt)
}

// startLoading requests a snapshot in the background so other markets keep moving.
func (m *binanceMarket) startLoading(ctx context.Context) {
	loading := make(chan binanceSnapshotResult, 1)
	m.loading = loading
	go func() {
		snapshot, err := m.fetchSnapshot(ctx)
		loading <- binanceSnapshotResult{snapshot, err}
	}()
}

func (m *binanceMarket) finishLoading(ctx context.Context, result binanceSnapshotResult) error {
	pending := m.pending
	m.loading, m.pending = nil, nil
	if result.err != nil {
		return fmt.Errorf("could not load the book: %w", result.err)
	}

	now := time.Now()
	if err := m.publish(ctx, types.UpdateSnapshot, result.snapshot.Bids, result.snapshot.Asks, now); err != nil {
		return err
	}
	m.loadedAt = now
	m.lastID = result.snapshot.LastID
	for _, event := range pending {
		if err := m.apply(ctx, event, now); err != nil {
			return err
		}
	}
	return nil
}

func (m *binanceMarket) apply(ctx context.Context, event binanceDepthEvent, receivedAt time.Time) error {
	if event.LastID <= m.lastID {
		return nil // The snapshot already includes it.
	}
	if event.FirstID > m.lastID+1 {
		return fmt.Errorf("%w: expected %d, got %d", errMissedUpdates, m.lastID+1, event.FirstID)
	}
	m.lastID = event.LastID
	return m.publish(ctx, types.UpdateDelta, event.Bids, event.Asks, receivedAt)
}

// publish waits when the engine's queue is full, because dropping a change would corrupt the book.
func (m *binanceMarket) publish(ctx context.Context, kind types.UpdateKind, rawBids, rawAsks [][2]string, receivedAt time.Time) error {
	bids, err := parseBinanceLevels(rawBids)
	if err != nil {
		return err
	}
	asks, err := parseBinanceLevels(rawAsks)
	if err != nil {
		return err
	}
	return m.dispatcher.SubmitBlocking(ctx, types.BookUpdate{
		Kind:            kind,
		Exchange:        "binance",
		Symbol:          m.symbol,
		Bids:            bids,
		Asks:            asks,
		Timestamp:       receivedAt,
		IngestionMicros: receivedAt.UnixMicro(),
	})
}

func parseBinanceLevels(raw [][2]string) ([]types.Level, error) {
	levels := make([]types.Level, len(raw))
	for i, pair := range raw {
		level, err := parseLevel(pair[0], pair[1])
		if err != nil {
			return nil, err
		}
		levels[i] = level
	}
	return levels, nil
}
