CREATE TABLE orders (
    id VARCHAR(64) NOT NULL CONSTRAINT order_id_uniq UNIQUE CHECK (length(id) > 0),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(16) NOT NULL DEFAULT 'NEW' CHECK (status IN ('NEW', 'PROCESSING', 'INVALID', 'PROCESSED')),
    accrual NUMERIC(18,2) CHECK (accrual >= 0),
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX orders_user_uploaded_idx ON orders (user_id, uploaded_at DESC);

CREATE INDEX orders_pending_status_idx ON orders (id) WHERE status IN ('NEW', 'PROCESSING');
