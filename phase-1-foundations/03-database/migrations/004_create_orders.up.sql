-- Phase 2-3: 주문 테이블
CREATE TABLE orders (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users(id),
    event_id         UUID NOT NULL REFERENCES events(id),
    seat_id          UUID NOT NULL REFERENCES seats(id),
    idempotency_key  VARCHAR(64) UNIQUE NOT NULL,
    status           VARCHAR(20) NOT NULL DEFAULT 'pending'
                     CHECK (status IN ('pending', 'paid', 'cancelled', 'expired')),
    amount           INTEGER NOT NULL CHECK (amount > 0),
    paid_at          TIMESTAMPTZ,
    expired_at       TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_orders_user ON orders(user_id, created_at DESC);
CREATE INDEX idx_orders_status_pending ON orders(status) WHERE status = 'pending';
CREATE INDEX idx_orders_seat ON orders(seat_id) WHERE status IN ('pending', 'paid');
