-- Phase 1: 이벤트 테이블
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE events (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title       VARCHAR(200) NOT NULL,
    venue       VARCHAR(200) NOT NULL,
    event_date  TIMESTAMPTZ NOT NULL,
    open_date   TIMESTAMPTZ NOT NULL,
    total_seats INTEGER NOT NULL CHECK (total_seats > 0),
    status      VARCHAR(20) NOT NULL DEFAULT 'upcoming'
                CHECK (status IN ('upcoming', 'open', 'soldout', 'closed')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 인덱스: 날짜순 목록 조회 최적화
CREATE INDEX idx_events_event_date ON events(event_date);
CREATE INDEX idx_events_status ON events(status);
