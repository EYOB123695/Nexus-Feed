CREATE TABLE alerts (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    symbol          TEXT NOT NULL,
    kind            TEXT NOT NULL,
    threshold       DOUBLE PRECISION NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    triggered_at    TIMESTAMPTZ, -- Empty while the alert is still waiting.
    triggered_value DOUBLE PRECISION
);

CREATE INDEX alerts_user_id_idx ON alerts (user_id);
CREATE INDEX alerts_waiting_idx ON alerts (id) WHERE triggered_at IS NULL;
