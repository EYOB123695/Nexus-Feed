# Progress

## Status
- In review: order book correctness (`fix/order-book-correctness`)
- Next: honest arbitrage (USD/USDT conversion and fees)

## Known issues
- Arbitrage still fires on about 99% of live updates. The gap is a steady ~0.05% on BTC, ETH and SOL
  (measured 2026-12-25), which points to Coinbase USD prices being treated as Binance USDT prices.
- Only the best bid and ask are read from each exchange, so the ladder shows two rows per side.
- The "LIVE" and "100% Health" labels in the UI are fixed text.
- A connection that goes silent without closing is not detected, so its last quote stays visible.
- WebSocket clients start subscribed to `ALL` and are never unsubscribed when they pick a symbol.
- The UI shows the conflation ratio (for example 8x) as "8% saved".

## Log
### 2026-12-25: Order book correctness
- Quotes are applied as one `BookUpdate`, so a new quote replaces the exchange's previous one.
- Levels are keyed by price and exchange, so two exchanges can share a price.
- A disconnected exchange's prices are removed.
- A lock protects each book from being read while it changes.
- "Ticks" now counts whole quotes. It used to count the bid and the ask separately.
- First tests for the engine and feed parsing.
