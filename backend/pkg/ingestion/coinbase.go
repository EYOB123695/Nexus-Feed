package ingestion

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"nexus-feed/backend/pkg/engine"
	"nexus-feed/backend/pkg/types"
)

const (
	coinbaseStreamURL = "wss://advanced-trade-ws.coinbase.com"
	// usdtProductID is the Coinbase market that prices one USDT in US dollars.
	usdtProductID = "USDT-USD"
)

type coinbaseSubscription struct {
	Type       string   `json:"type"`
	Channel    string   `json:"channel"`
	ProductIDs []string `json:"product_ids"`
}

// coinbaseMessage is numbered per connection, starting at 0, across all channels.
type coinbaseMessage struct {
	Type        string          `json:"type"` // Only set to "error".
	Message     string          `json:"message"`
	Channel     string          `json:"channel"`
	SequenceNum int64           `json:"sequence_num"`
	Events      []coinbaseEvent `json:"events"`
}

type coinbaseEvent struct {
	Type      string                `json:"type"` // "snapshot" or "update"
	ProductID string                `json:"product_id"`
	Updates   []coinbaseLevelUpdate `json:"updates"`
	Tickers   []coinbaseTicker      `json:"tickers"`
	Trades    []coinbaseTrade       `json:"trades"`
}

type coinbaseLevelUpdate struct {
	Side     string `json:"side"` // "bid" or "offer"
	Price    string `json:"price_level"`
	Quantity string `json:"new_quantity"`
}

type coinbaseTrade struct {
	ID        string    `json:"trade_id"`
	ProductID string    `json:"product_id"`
	Price     string    `json:"price"`
	Size      string    `json:"size"`
	Time      time.Time `json:"time"`
	MakerSide string    `json:"side"` // "BUY" or "SELL"
}

type coinbaseTicker struct {
	ProductID string `json:"product_id"`
	BestBid   string `json:"best_bid"`
	BestAsk   string `json:"best_ask"`
}

// CoinbaseAdapter manages a live WebSocket connection to Coinbase's public depth and trade feeds.
// Its markets are priced in USD, so it also streams the USDT rate to compare them with Binance.
type CoinbaseAdapter struct {
	symbols    []string
	dispatcher *engine.Dispatcher
	onTrade    TradeHandler
	monitor    *feedMonitor
	streamURL  string
	rate       types.Rate // The latest USDT rate, zero while unknown.
}

// NewCoinbaseAdapter constructs and initializes a new CoinbaseAdapter.
func NewCoinbaseAdapter(symbols []string, dispatcher *engine.Dispatcher, onTrade TradeHandler) *CoinbaseAdapter {
	return &CoinbaseAdapter{
		symbols:    symbols,
		dispatcher: dispatcher,
		onTrade:    onTrade,
		monitor:    newFeedMonitor("coinbase"),
		streamURL:  coinbaseStreamURL,
	}
}

// Start launches the Coinbase ingestion loop with automatic reconnection.
func (c *CoinbaseAdapter) Start(ctx context.Context) {
	runWithReconnect(ctx, "Coinbase", c.monitor, c.connectAndStream)
}

// Health returns the state of the connection. Its latency fields are left empty.
func (c *CoinbaseAdapter) Health() types.FeedHealth {
	return c.monitor.health()
}

// connectAndStream keeps every symbol's book up to date until the connection fails or misses an update.
func (c *CoinbaseAdapter) connectAndStream(ctx context.Context) error {
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, c.streamURL, nil)
	if err != nil {
		return fmt.Errorf("failed to dial Coinbase: %w", err)
	}
	defer conn.Close()
	// Quotes from a dropped connection are no longer valid, so remove them until we reconnect.
	defer clearBooks(ctx, c.dispatcher, "coinbase", c.symbols)

	// Hide prices until this connection reports a current USDT rate.
	if err := c.publishRate(ctx, types.Rate{}, time.Now()); err != nil {
		return err
	}

	productIDs := make([]string, len(c.symbols))
	for i, symbol := range c.symbols {
		productIDs[i] = c.toCoinbaseProductID(symbol)
	}
	for _, subscription := range []coinbaseSubscription{
		{Type: "subscribe", Channel: "ticker", ProductIDs: []string{usdtProductID}},
		{Type: "subscribe", Channel: "level2", ProductIDs: productIDs},
		{Type: "subscribe", Channel: "market_trades", ProductIDs: productIDs},
	} {
		if err := conn.WriteJSON(subscription); err != nil {
			return fmt.Errorf("failed to send subscription message: %w", err)
		}
	}
	log.Printf("[Coinbase] Connected successfully. Subscribed to: %v", productIDs)

	for nextSequence := int64(0); ctx.Err() == nil; nextSequence++ {
		rawMsg, receivedAt, err := c.monitor.read(conn)
		if err != nil {
			return err
		}

		var msg coinbaseMessage
		if err := json.Unmarshal(rawMsg, &msg); err != nil {
			return fmt.Errorf("unreadable message: %w", err)
		}
		if msg.Type == "error" {
			return fmt.Errorf("Coinbase reported: %s", msg.Message)
		}
		if msg.SequenceNum != nextSequence {
			return fmt.Errorf("%w: expected %d, got %d", errMissedUpdates, nextSequence, msg.SequenceNum)
		}
		if err := c.handle(ctx, msg, receivedAt); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (c *CoinbaseAdapter) handle(ctx context.Context, msg coinbaseMessage, receivedAt time.Time) error {
	for _, event := range msg.Events {
		switch msg.Channel {
		case "l2_data":
			if err := c.publishLevels(ctx, event, receivedAt); err != nil {
				return err
			}
		case "market_trades":
			// The snapshot repeats old trades, so only new ones are used.
			if event.Type == "snapshot" {
				continue
			}
			for _, trade := range event.Trades {
				if err := c.handleTrade(trade); err != nil {
					return err
				}
			}
		case "ticker":
			for _, ticker := range event.Tickers {
				if ticker.ProductID != usdtProductID {
					continue
				}
				rate, err := usdToUSDT(ticker)
				if err != nil {
					return err
				}
				if err := c.publishRate(ctx, rate, receivedAt); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (c *CoinbaseAdapter) handleTrade(trade coinbaseTrade) error {
	if c.rate == (types.Rate{}) {
		return nil
	}
	level, err := parseLevel(trade.Price, trade.Size)
	if err != nil {
		return err
	}
	// Coinbase reports the side of the order that was waiting, so the taker is the other one.
	side := types.Sell
	if trade.MakerSide == "SELL" {
		side = types.Buy
	}
	c.onTrade(types.Trade{
		ID:         trade.ID,
		Exchange:   "coinbase",
		Symbol:     c.normalizeSymbol(trade.ProductID),
		Side:       side,
		Price:      level.Price * (c.rate.Bid + c.rate.Ask) / 2,
		Quantity:   level.Quantity,
		TimeMillis: trade.Time.UnixMilli(),
	})
	return nil
}

// publishLevels waits when the engine's queue is full, because dropping a change would corrupt the book.
func (c *CoinbaseAdapter) publishLevels(ctx context.Context, event coinbaseEvent, receivedAt time.Time) error {
	update := types.BookUpdate{
		Kind:      types.UpdateDelta,
		Exchange:  "coinbase",
		Symbol:    c.normalizeSymbol(event.ProductID),
		Timestamp: receivedAt,
	}
	if event.Type == "snapshot" {
		update.Kind = types.UpdateSnapshot
	}
	for _, change := range event.Updates {
		level, err := parseLevel(change.Price, change.Quantity)
		if err != nil {
			return err
		}
		if change.Side == "bid" {
			update.Bids = append(update.Bids, level)
		} else {
			update.Asks = append(update.Asks, level)
		}
	}
	return c.dispatcher.SubmitBlocking(ctx, update)
}

func (c *CoinbaseAdapter) publishRate(ctx context.Context, rate types.Rate, receivedAt time.Time) error {
	c.rate = rate
	for _, symbol := range c.symbols {
		err := c.dispatcher.SubmitBlocking(ctx, types.BookUpdate{
			Kind:      types.UpdateRate,
			Exchange:  "coinbase",
			Symbol:    symbol,
			Rate:      rate,
			Timestamp: receivedAt,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// usdToUSDT uses the price each trade would really get: selling a coin for USD means buying USDT
// at the ask, and buying a coin with USD means selling USDT at the bid.
func usdToUSDT(ticker coinbaseTicker) (types.Rate, error) {
	bid, bidErr := strconv.ParseFloat(ticker.BestBid, 64)
	ask, askErr := strconv.ParseFloat(ticker.BestAsk, 64)
	if bidErr != nil || askErr != nil || bid <= 0 || ask <= 0 {
		return types.Rate{}, fmt.Errorf("unusable USDT rate: bid %q, ask %q", ticker.BestBid, ticker.BestAsk)
	}
	return types.Rate{Bid: 1 / ask, Ask: 1 / bid}, nil
}

// toCoinbaseProductID converts standard symbol format (e.g. "BTC-USDT") to Coinbase format (e.g. "BTC-USD").
func (c *CoinbaseAdapter) toCoinbaseProductID(symbol string) string {
	symbol = strings.ToUpper(symbol)
	if strings.HasSuffix(symbol, "-USDT") {
		return strings.TrimSuffix(symbol, "-USDT") + "-USD"
	}
	return symbol
}

// normalizeSymbol normalizes Coinbase product ID (e.g. "BTC-USD") to common engine symbol (e.g. "BTC-USDT").
func (c *CoinbaseAdapter) normalizeSymbol(productID string) string {
	productID = strings.ToUpper(productID)
	if strings.HasSuffix(productID, "-USD") {
		return strings.TrimSuffix(productID, "-USD") + "-USDT"
	}
	return productID
}
