# Roadmap

Each item is about one PR, in order.

## 1. Correct engine
- [x] Order book correctness: replace old quotes, keep both exchanges at a price, safe reads
- [ ] Honest arbitrage: convert USD to USDT prices and subtract fees
- [ ] Real L2 depth from both exchanges, with sequence-gap detection and resync
- [ ] Stale-feed detection, and real feed health in the UI

## 2. Basics
- [ ] CI (tests, race detector, lint, build), Docker Compose and a main README
- [ ] PostgreSQL and login
- [ ] Saved watchlists and layouts

## 3. Terminal UI
- [ ] Command bar and keyboard shortcuts
- [ ] Resizable panels
- [ ] Candlestick and depth charts
- [ ] Trade tape and price alerts

## 4. Standout features
- [ ] Record and replay market data
- [ ] Paper trading with profit and loss
- [ ] p50/p99 latency, benchmarks and load tests
- [ ] Kraken as a third exchange
