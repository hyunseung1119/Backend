# ADR-002: 좌석 선점에 Redis 분산락 사용

## Status
Accepted

## Context
동시에 여러 사용자가 같은 좌석을 선택할 수 있다.
이중 예약을 방지하면서 성능을 유지해야 한다.

## Options

### A) DB 비관적 락 (SELECT FOR UPDATE)
- PostgreSQL 행 레벨 락
- 장점: 강한 정합성
- 단점: DB 부하 증가, 데드락 위험, 10분 점유에 부적합

### B) DB 낙관적 락 (Version column)
- 업데이트 시 버전 비교
- 장점: 읽기 성능 좋음
- 단점: 동시성 높으면 재시도 폭발

### C) Redis 분산락 (SET NX EX) ← 선택
- Redis에서 좌석별 락 획득
- 장점: 빠름 (< 1ms), TTL 자동 해제
- 단점: Redis 장애 시 락 유실 가능

## Decision
**Option C: Redis 분산락**을 메인으로 사용하되,
**PostgreSQL UNIQUE constraint를 최종 안전망**으로 사용한다.

## Implementation
```
1. Redis SET seat:{seat_id} user_id NX EX 600  (10분 TTL)
2. 성공 → 좌석 상태 held로 업데이트 (DB)
3. 결제 완료 → 좌석 상태 reserved (DB), 락 해제 (Redis)
4. 타임아웃 → TTL 만료로 자동 해제, DB도 available로 복구
5. 최종 방어: orders 테이블의 UNIQUE(seat_id) + status check
```

## Consequences
- Redlock은 사용하지 않음 (Martin Kleppmann 비판 인지, 단일 Redis로 충분)
- Redis 장애 시 DB 레벨 체크가 이중 예약 방지
- 분산 환경에서 "완벽한 락은 없다"는 것을 설계에 반영
