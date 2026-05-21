CREATE TABLE IF NOT EXISTS payments (
    id             UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id       VARCHAR(50)   NOT NULL,
    user_id        VARCHAR(50)   NOT NULL,
    amount         NUMERIC(12,2) NOT NULL,
    method         VARCHAR(30)   NOT NULL DEFAULT 'card',
    status         VARCHAR(20)   NOT NULL DEFAULT 'pending',
    transaction_no VARCHAR(100)  NOT NULL DEFAULT '',
    global_count   INT           NOT NULL DEFAULT 0,
    error_message  TEXT,
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payments_user ON payments(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_payments_order ON payments(order_id);
