package engine

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"nexus-feed/backend/pkg/types"
)

// OutputHandler is a callback function signature invoked whenever a consolidated book is updated.
type OutputHandler func(snapshot types.ConsolidatedBook, arb *types.ArbitrageOpportunity)

// Dispatcher coordinates high-throughput market tick ingestion, routes ticks to the
// corresponding consolidated order books, detects arbitrage, and forwards updates downstream.
type Dispatcher struct {
	books            map[string]*ConsolidatedOrderBook
	updateChan       chan types.BookUpdate
	outputHandler    OutputHandler
	fees             TakerFees
	ticksCount       uint64
	totalLatencyNano int64
	startTime        time.Time
	mu               sync.RWMutex
}

// NewDispatcher initializes a new engine Dispatcher with a specified buffer size for incoming updates.
// Arbitrage is only reported when it is profitable after the given taker fees.
func NewDispatcher(bufferSize int, fees TakerFees, handler OutputHandler) *Dispatcher {
	if bufferSize <= 0 {
		bufferSize = 65536
	}

	return &Dispatcher{
		books:         make(map[string]*ConsolidatedOrderBook),
		updateChan:    make(chan types.BookUpdate, bufferSize),
		outputHandler: handler,
		fees:          fees,
		startTime:     time.Now(),
	}
}

// Submit enqueues an exchange update into the dispatcher's buffered queue.
func (d *Dispatcher) Submit(update types.BookUpdate) bool {
	select {
	case d.updateChan <- update:
		return true
	default:
		return false
	}
}

// SubmitBlocking pushes an update into the queue, blocking until space is available or context cancelled.
func (d *Dispatcher) SubmitBlocking(ctx context.Context, update types.BookUpdate) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case d.updateChan <- update:
		return nil
	}
}

// GetUpdateChannel returns the raw write-only input channel for direct pipe integration.
func (d *Dispatcher) GetUpdateChannel() chan<- types.BookUpdate {
	return d.updateChan
}

// getOrCreateBook retrieves the ConsolidatedOrderBook for a symbol, creating one safely if not present.
func (d *Dispatcher) getOrCreateBook(symbol string) *ConsolidatedOrderBook {
	d.mu.RLock()
	book, exists := d.books[symbol]
	d.mu.RUnlock()
	if exists {
		return book
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if book, exists = d.books[symbol]; exists {
		return book
	}

	book = NewConsolidatedOrderBook(symbol, d.fees)
	d.books[symbol] = book
	return book
}

// Start begins processing market ticks from the input queue in a dedicated single-threaded event loop.
func (d *Dispatcher) Start(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case update, ok := <-d.updateChan:
			if !ok {
				return
			}
			d.processUpdate(update)
		}
	}
}

// processUpdate routes the update to the appropriate symbol book, updates metrics, and dispatches downstream.
func (d *Dispatcher) processUpdate(update types.BookUpdate) {
	now := time.Now()
	if update.IngestionMicros > 0 {
		latencyNano := now.UnixNano() - (update.IngestionMicros * 1000)
		if latencyNano > 0 {
			atomic.AddInt64(&d.totalLatencyNano, latencyNano)
		}
	}

	book := d.getOrCreateBook(update.Symbol)
	snapshot, arb := book.ApplyUpdate(update)
	atomic.AddUint64(&d.ticksCount, 1)

	if d.outputHandler != nil {
		d.outputHandler(snapshot, arb)
	}
}

// GetBook returns a pointer to a symbol's consolidated book in a thread-safe manner.
func (d *Dispatcher) GetBook(symbol string) (*ConsolidatedOrderBook, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	book, exists := d.books[symbol]
	return book, exists
}

// GetActiveSymbols returns a list of all symbols currently tracked in the engine.
func (d *Dispatcher) GetActiveSymbols() []string {
	d.mu.RLock()
	defer d.mu.RUnlock()

	symbols := make([]string, 0, len(d.books))
	for symbol := range d.books {
		symbols = append(symbols, symbol)
	}
	return symbols
}

// GetMetrics aggregates and computes real-time performance and telemetry metrics.
func (d *Dispatcher) GetMetrics() types.SystemMetrics {
	totalTicks := atomic.LoadUint64(&d.ticksCount)
	elapsedSec := time.Since(d.startTime).Seconds()

	var msgPerSec float64
	if elapsedSec > 0 {
		msgPerSec = float64(totalTicks) / elapsedSec
	}

	var avgLatencyMicros float64
	totalLatency := atomic.LoadInt64(&d.totalLatencyNano)
	if totalTicks > 0 && totalLatency > 0 {
		avgLatencyMicros = (float64(totalLatency) / float64(totalTicks)) / 1000.0
	}

	chanLen := len(d.updateChan)
	chanCap := cap(d.updateChan)
	var saturationPct float64
	if chanCap > 0 {
		saturationPct = (float64(chanLen) / float64(chanCap)) * 100.0
	}

	d.mu.RLock()
	exchangesMap := make(map[string]struct{})
	for _, book := range d.books {
		for _, exName := range book.ActiveExchanges() {
			exchangesMap[exName] = struct{}{}
		}
	}
	activeExchanges := len(exchangesMap)
	d.mu.RUnlock()

	return types.SystemMetrics{
		TicksProcessed:       totalTicks,
		MessagesPerSec:       msgPerSec,
		AverageLatencyMicros: avgLatencyMicros,
		BufferSaturationPct:  saturationPct,
		ActiveExchanges:      activeExchanges,
		LastAuditTime:        time.Now().UnixNano() / 1000,
	}
}

// Close gracefully closes the input tick channel.
func (d *Dispatcher) Close() {
	close(d.updateChan)
}
