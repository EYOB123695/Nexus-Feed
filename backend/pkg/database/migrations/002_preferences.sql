CREATE TABLE preferences (
    user_id          BIGINT PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    watchlist        TEXT[] NOT NULL,
    last_symbol      TEXT NOT NULL,
    binance_fee_bps  DOUBLE PRECISION NOT NULL,
    coinbase_fee_bps DOUBLE PRECISION NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
