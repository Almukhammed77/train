CREATE TABLE IF NOT EXISTS notifications (
    id       UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id  VARCHAR(50) NOT NULL,
    order_id VARCHAR(50) NOT NULL DEFAULT '',
    type     VARCHAR(50) NOT NULL,
    channel  VARCHAR(20) NOT NULL DEFAULT 'email',
    message  TEXT        NOT NULL DEFAULT '',
    sent_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    is_read  BOOLEAN     NOT NULL DEFAULT false
);
CREATE INDEX IF NOT EXISTS idx_notif_user ON notifications(user_id, sent_at DESC);
