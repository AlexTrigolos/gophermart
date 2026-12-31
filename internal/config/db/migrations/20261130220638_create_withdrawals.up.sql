CREATE TABLE withdrawals (
    id INTEGER PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    order_id VARCHAR(64) NOT NULL,
    sum NUMERIC(18,2) NOT NULL CHECK (sum > 0),
    processed_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX withdrawals_user_processed_idx ON withdrawals (user_id, processed_at DESC);