# k6 Load Test Scenarios

## 시나리오 목록

### 1. Smoke Test
```
VUs: 5, Duration: 1min
목적: 기본 동작 검증
```

### 2. Queue Spike (핵심)
```
Stages:
  0s  → 100 VUs  (사전 대기)
  10s → 10,000 VUs (티켓 오픈 순간)
  60s → 10,000 VUs (유지)
  90s → 100 VUs  (감소)

측정:
  - 대기열 진입 p99 latency
  - WebSocket 연결 성공률
  - 순번 응답 정확성
```

### 3. Reservation Flow
```
VUs: 500 (Leaky Bucket 통과 후)
Duration: 10min

측정:
  - 좌석 선점 p99 latency
  - 이중 예약 발생 건수 (0이어야 함)
  - DB connections 사용률
```

### 4. Payment Under Load
```
VUs: 200
Duration: 5min

측정:
  - 결제 p99 latency
  - 멱등성 키 중복 요청 처리 정확성
  - 타임아웃 후 좌석 해제 정확성
```

### 5. Soak Test
```
VUs: 100
Duration: 2hours

측정:
  - 메모리 누수
  - 커넥션 풀 고갈
  - Redis 메모리 증가
```

## 핵심 지표 목표

| 지표 | 목표 |
|------|------|
| p95 latency | < 200ms |
| p99 latency | < 500ms |
| RPS (대기열 진입) | 10,000+ |
| Error rate | < 0.1% |
| 좌석 이중 예약 | 0건 |
| CPU usage (peak) | < 70% |
| Memory usage (peak) | < 80% |
| DB connections (peak) | < pool max 80% |
| Cache hit rate | > 95% |
