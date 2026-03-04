-- Phase 1: 좌석 테이블
CREATE TABLE seats (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id    UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    section     VARCHAR(10) NOT NULL,
    row_num     INTEGER NOT NULL CHECK (row_num > 0),
    seat_num    INTEGER NOT NULL CHECK (seat_num > 0),
    grade       VARCHAR(20) NOT NULL CHECK (grade IN ('VIP', 'R', 'S', 'A')),
    price       INTEGER NOT NULL CHECK (price > 0),
    status      VARCHAR(20) NOT NULL DEFAULT 'available'
                CHECK (status IN ('available', 'held', 'reserved')),
    held_until  TIMESTAMPTZ,
    UNIQUE (event_id, section, row_num, seat_num)
);

CREATE INDEX idx_seats_event_status ON seats(event_id, status);
CREATE INDEX idx_seats_held_until ON seats(held_until) WHERE status = 'held';
