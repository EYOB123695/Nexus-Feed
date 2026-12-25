package ingestion

import (
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"nexus-feed/backend/pkg/types"
)

const (
	// delayedAfter is how old the last message can be before a feed counts as delayed.
	delayedAfter = 2 * time.Second
	// defaultSilenceLimit is how long a feed can stay silent before we give up on the connection.
	// These markets normally send several messages per second.
	defaultSilenceLimit = 10 * time.Second
)

// feedMonitor reads one exchange's messages and remembers how healthy the connection is.
type feedMonitor struct {
	exchange     string
	silenceLimit time.Duration

	mu            sync.Mutex
	lastMessageAt time.Time // Zero while there is no working connection.
	reconnects    int
	missedUpdates int
}

func newFeedMonitor(exchange string) *feedMonitor {
	return &feedMonitor{exchange: exchange, silenceLimit: defaultSilenceLimit}
}

// read returns the next message and when it arrived. It fails when the feed stays silent, because
// a connection can look open long after the exchange stopped sending.
func (m *feedMonitor) read(conn *websocket.Conn) ([]byte, time.Time, error) {
	conn.SetReadDeadline(time.Now().Add(m.silenceLimit))
	_, message, err := conn.ReadMessage()
	receivedAt := time.Now()
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return nil, receivedAt, fmt.Errorf("no messages for %v", m.silenceLimit)
		}
		return nil, receivedAt, fmt.Errorf("read error: %w", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastMessageAt = receivedAt
	return message, receivedAt, nil
}

// disconnected records why a connection ended.
func (m *feedMonitor) disconnected(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastMessageAt = time.Time{}
	m.reconnects++
	if errors.Is(err, errMissedUpdates) {
		m.missedUpdates++
	}
}

func (m *feedMonitor) health() types.FeedHealth {
	m.mu.Lock()
	defer m.mu.Unlock()

	health := types.FeedHealth{
		Exchange:      m.exchange,
		Status:        types.FeedOffline,
		Reconnects:    m.reconnects,
		MissedUpdates: m.missedUpdates,
	}
	if m.lastMessageAt.IsZero() {
		return health
	}
	age := time.Since(m.lastMessageAt)
	health.LastMessageAgeMillis = age.Milliseconds()
	health.Status = types.FeedLive
	if age > delayedAfter {
		health.Status = types.FeedDelayed
	}
	return health
}
