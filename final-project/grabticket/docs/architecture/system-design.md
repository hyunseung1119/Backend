# GrabTicket System Design Document

## 1. 요구사항

### 기능 요구사항
- 사용자가 이벤트(콘서트/공연) 목록 조회 및 검색
- 티켓 오픈 시 가상 대기열 자동 활성화
- 대기 순번 실시간 확인 (WebSocket)
- 입장 후 좌석 선택 및 예약 (10분 제한)
- 결제 처리 (멱등성 보장)
- 예약 확정/취소 알림

### 비기능 요구사항
- **가용성**: 99.9% (월 43분 다운타임)
- **동시 접속**: 50,000+ 대기열 진입
- **처리량**: 10,000+ RPS (대기열), 500+ RPS (예약)
- **지연시간**: p99 < 500ms
- **정합성**: 좌석 이중 예약 0건
- **공정성**: 선착순 FIFO 보장

## 2. 용량 산정

### 시나리오: BTS 콘서트 (5만석)

```
오픈 시점 동시 접속: 100,000명
대기열 진입 RPS:     100,000 / 10초 = 10,000 RPS
입장 속도:           50명/초 (Leaky Bucket)
전체 입장 시간:      100,000 / 50 = 2,000초 ≈ 33분
좌석 선택 + 결제:    평균 3분/건
동시 예약 세션:      50 × 180초 = 최대 9,000 세션

DB 쓰기 (예약 확정): 50 TPS
DB 읽기 (좌석 조회): 500 QPS (캐시 후 50 QPS)
Redis 명령:          10,000+ ops/sec (대기열 + 락 + 캐시)
```

### 인프라 산정

| 구성요소 | 스펙 | 수량 |
|----------|------|------|
| API Gateway Pod | 2 vCPU, 1GB | 4-8 (HPA) |
| Queue Service Pod | 2 vCPU, 512MB | 2-4 |
| Ticket Service Pod | 2 vCPU, 1GB | 2-4 |
| Payment Service Pod | 1 vCPU, 512MB | 2 |
| Notification Pod | 1 vCPU, 512MB | 2 |
| RDS PostgreSQL | db.r6g.large | 1 (Multi-AZ) |
| ElastiCache Redis | cache.r6g.large | 3 (Cluster) |
| Kafka/MSK | kafka.m5.large | 3 brokers |

### 월간 예상 비용 (AWS ap-northeast-2)

| 서비스 | 예상 비용 |
|--------|----------|
| EKS + EC2 (Worker) | ~$500 |
| RDS (db.r6g.large, Multi-AZ) | ~$400 |
| ElastiCache (3 nodes) | ~$300 |
| MSK (3 brokers) | ~$400 |
| ALB + NAT + S3 + CloudFront | ~$100 |
| **합계** | **~$1,700/월** |

> 학습용이므로 dev 환경은 최소 스펙으로 ~$200/월 수준으로 운영 가능

## 3. Database Schema

### events (이벤트/공연)
```sql
CREATE TABLE events (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title       VARCHAR(200) NOT NULL,
    venue       VARCHAR(200) NOT NULL,
    event_date  TIMESTAMPTZ NOT NULL,
    open_date   TIMESTAMPTZ NOT NULL,       -- 티켓 오픈 시각
    total_seats INTEGER NOT NULL,
    status      VARCHAR(20) DEFAULT 'upcoming',  -- upcoming, open, soldout, closed
    created_at  TIMESTAMPTZ DEFAULT now(),
    updated_at  TIMESTAMPTZ DEFAULT now()
);
```

### seats (좌석)
```sql
CREATE TABLE seats (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id    UUID NOT NULL REFERENCES events(id),
    section     VARCHAR(10) NOT NULL,        -- A, B, C, VIP
    row_num     INTEGER NOT NULL,
    seat_num    INTEGER NOT NULL,
    grade       VARCHAR(20) NOT NULL,        -- VIP, R, S, A
    price       INTEGER NOT NULL,
    status      VARCHAR(20) DEFAULT 'available',  -- available, held, reserved
    held_until  TIMESTAMPTZ,                 -- 선점 만료 시각
    UNIQUE (event_id, section, row_num, seat_num)
);
CREATE INDEX idx_seats_event_status ON seats(event_id, status);
```

### orders (주문)
```sql
CREATE TABLE orders (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users(id),
    event_id         UUID NOT NULL REFERENCES events(id),
    seat_id          UUID NOT NULL REFERENCES seats(id),
    idempotency_key  VARCHAR(64) UNIQUE NOT NULL,
    status           VARCHAR(20) DEFAULT 'pending',  -- pending, paid, cancelled, expired
    amount           INTEGER NOT NULL,
    paid_at          TIMESTAMPTZ,
    expired_at       TIMESTAMPTZ,
    created_at       TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX idx_orders_user ON orders(user_id, created_at DESC);
CREATE INDEX idx_orders_status ON orders(status) WHERE status = 'pending';
```

### users (사용자)
```sql
CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       VARCHAR(255) UNIQUE NOT NULL,
    password    VARCHAR(255) NOT NULL,       -- bcrypt hash
    name        VARCHAR(100) NOT NULL,
    role        VARCHAR(20) DEFAULT 'user',  -- user, admin
    created_at  TIMESTAMPTZ DEFAULT now()
);
```

## 4. Redis 데이터 구조

```
# 대기열 (Sorted Set: score = timestamp)
queue:{event_id}                ZADD score=timestamp member=user_id

# 대기열 크기
queue:{event_id}:size           STRING (counter)

# 입장 토큰 (입장 허용된 사용자)
admission:{event_id}:{user_id}  STRING token (TTL 600초)

# 좌석 분산락
lock:seat:{seat_id}             STRING user_id (TTL 600초)

# Rate Limiting
ratelimit:{ip}:{endpoint}       STRING count (TTL 60초)

# 이벤트 캐시
cache:event:{event_id}          STRING json (TTL 300초)

# 좌석 현황 캐시
cache:seats:{event_id}          STRING json (TTL 10초, 짧은 TTL)
```

## 5. API Design

### REST API (외부)

| Method | Path | 설명 |
|--------|------|------|
| POST | /api/v1/auth/register | 회원가입 |
| POST | /api/v1/auth/login | 로그인 (JWT 발급) |
| POST | /api/v1/auth/refresh | 토큰 갱신 |
| GET | /api/v1/events | 이벤트 목록 |
| GET | /api/v1/events/:id | 이벤트 상세 |
| POST | /api/v1/events/:id/queue | 대기열 진입 |
| GET | /api/v1/events/:id/queue/position | 대기 순번 조회 |
| GET | /api/v1/events/:id/seats | 좌석 현황 (입장 토큰 필요) |
| POST | /api/v1/events/:id/reserve | 좌석 예약 (입장 토큰 필요) |
| POST | /api/v1/orders/:id/pay | 결제 (멱등성 키 필요) |
| GET | /api/v1/orders | 내 주문 목록 |
| GET | /api/v1/orders/:id | 주문 상세 |

### gRPC (내부 서비스 간)

```protobuf
service TicketService {
  rpc GetEvent(GetEventRequest) returns (Event);
  rpc GetAvailableSeats(GetSeatsRequest) returns (SeatList);
  rpc ReserveSeat(ReserveSeatRequest) returns (Reservation);
  rpc ReleaseSeat(ReleaseSeatRequest) returns (ReleaseResult);
}

service PaymentService {
  rpc ProcessPayment(PaymentRequest) returns (PaymentResult);
  rpc RefundPayment(RefundRequest) returns (RefundResult);
}
```

## 6. Kafka Topics

| Topic | Producer | Consumer | Partition Key |
|-------|----------|----------|--------------|
| ticket.reserved | ticket-service | payment-service, notification | event_id |
| payment.completed | payment-service | ticket-service, notification | order_id |
| payment.failed | payment-service | ticket-service, notification | order_id |
| payment.timeout | scheduler | ticket-service, notification | order_id |
| seat.released | ticket-service | queue-service, notification | event_id |

## 7. 장애 시나리오 + 대응

| 시나리오 | 영향 | 대응 |
|----------|------|------|
| Redis 다운 | 대기열 불가 | ElastiCache Multi-AZ 자동 페일오버 |
| DB 다운 | 예약 불가 | RDS Multi-AZ 자동 페일오버 (< 30초) |
| Kafka 다운 | 이벤트 유실 | SQS DLQ 폴백, 메시지 재처리 |
| Payment 서비스 장애 | 결제 불가 | 서킷브레이커 → 사용자에게 재시도 안내 |
| 네트워크 파티션 | 분산락 불일치 | PostgreSQL UNIQUE constraint가 최종 방어선 |
| 대기열 폭주 | 메모리 부족 | Redis Cluster 수평 확장 + 대기열 상한 설정 |
