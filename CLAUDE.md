# Nexus-Feed

Real-time market data engine and trading terminal. It merges Binance and Coinbase quotes into one
order book per symbol, detects cross-exchange arbitrage and streams the result to a browser.
It is a portfolio project aimed at market-data engineering roles, so correctness, tests and honest
performance numbers matter more than the number of features.

Read `PROGRESS.md` before starting work and update it in every PR. The plan is in `ROADMAP.md`.

## Layout
- `backend/` (Go): `pkg/ingestion` (exchange feeds) -> `pkg/engine` (order books, arbitrage) ->
  `pkg/conflation` (50 ms batching) -> `pkg/stream` (WebSocket hub). Entry point: `cmd/server`.
- `frontend/` (Next.js): the terminal UI. Needs Node 20.9 or newer.

## Commands
- Backend, from `backend/`: `go run ./cmd/server`, `go vet ./...`, `go test ./...`,
  `go test -race ./...` (needs a C compiler)
- Frontend, from `frontend/`: `npm install`, `npm run dev`, `npm run lint`, `npm run build`

## Engine rules
- Exchanges send `types.BookUpdate`. `UpdateSnapshot` replaces that exchange's book;
  `UpdateDelta` changes only the listed levels. Top-of-book feeds must use snapshots.
- When a feed disconnects, clear its book. Never show or trade on stale prices.
- Global book levels are keyed by price and exchange.
- `ConsolidatedOrderBook` is read by HTTP handlers while the dispatcher writes: hold `mu`.

## Workflow
- One feature per branch and per PR. Never push to `main`; the owner reviews and merges.
- Every fix or feature comes with tests.
- UI text and docs must describe what the code really does.
- After opening a PR, explain it to the owner in text and as an audio file.
- Start the next feature only after the owner says the last PR is merged.
