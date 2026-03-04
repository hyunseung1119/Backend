# GrabTicket — 실시간 대기열 기반 티켓 예약 플랫폼

> 수만 명이 동시 접속하는 티켓팅 상황에서 공정하고 안정적인 예약을 보장하는 시스템

## Why This Project?

"대규모 트래픽을 어떻게 처리하셨나요?"

이 질문에 **수치와 아키텍처로 답할 수 있는** 프로젝트입니다.

### 일반 이커머스 vs GrabTicket

| | 일반 CRUD 이커머스 | GrabTicket |
|---|---|---|
| 트래픽 패턴 | 균등 분산 | **수초 내 폭발적 스파이크** |
| 핵심 문제 | 상품 CRUD | **동시성 제어 + 공정성 보장** |
| 재고 처리 | 일반 감소 | **분산락 + 멱등성 + 보상 트랜잭션** |
| 사용자 경험 | 바로 구매 | **대기열 → 순번 → 시간 내 결제** |
| 면접 임팩트 | 중 | **상** (모든 기술이 "왜" 필요한지 설명 가능) |

## System Architecture

```
┌──────────────────────────────────────────────────────────────────┐
│                         CloudFront + S3                          │
│                    (대기열 UI 정적 호스팅)                          │
├──────────────────────────────────────────────────────────────────┤
│                        ALB (L7 Load Balancer)                    │
├──────────┬───────────────────────────────────────────────────────┤
│          │                                                       │
│  ┌───────▼────────┐   ┌─────────────────┐  ┌──────────────────┐ │
│  │  API Gateway    │──▶│  Queue Service   │  │  Notification    │ │
│  │  (Go / Gin)     │   │  (Go)            │  │  Service         │ │
│  │                 │   │  가상 대기열 관리   │  │  (NestJS + WS)   │ │
│  │  - 인증/인가     │   │  - 입장 순번 발급  │  │  - 실시간 순번    │ │
│  │  - Rate Limit   │   │  - 입장 토큰 발급  │  │  - 예약 알림      │ │
│  │  - 요청 라우팅   │   │  - Leaky Bucket  │  │  - 결제 결과      │ │
│  └───────┬────────┘   └────────┬────────┘  └────────▲─────────┘ │
│          │                     │                     │           │
│  ┌───────▼────────┐   ┌───────▼────────┐           │           │
│  │  Ticket Service │   │  Payment       │    Kafka / SQS        │
│  │  (Go / gRPC)   │   │  Service       │  (이벤트 드리븐)       │
│  │                 │   │  (Go / gRPC)   │           │           │
│  │  - 이벤트 관리   │   │  - 결제 처리    │           │           │
│  │  - 좌석 선점     │   │  - 멱등성 보장  │           │           │
│  │  - 재고 정합성   │   │  - 타임아웃     │           │           │
│  └───────┬────────┘   └───────┬────────┘           │           │
│          │                     │                     │           │
├──────────▼─────────────────────▼─────────────────────┘───────────┤
│  PostgreSQL (RDS)  │  Redis (ElastiCache)  │  Kafka (MSK/Docker) │
│  - 이벤트/좌석     │  - 대기열 순번         │  - 이벤트 스트림     │
│  - 주문/결제       │  - 분산락             │  - 비동기 처리       │
│  - 사용자          │  - 캐시/세션          │                     │
│                    │  - Rate Limit         │                     │
├────────────────────┴──────────────────────┴─────────────────────┤
│  EKS + Terraform + ArgoCD  │  GitHub Actions CI/CD              │
├────────────────────────────┴────────────────────────────────────┤
│  OTel → Prometheus + Grafana (or CloudWatch) │ Sentry │ k6     │
└─────────────────────────────────────────────────────────────────┘
```

## Core Services

### 1. API Gateway (Go + Gin)
- JWT 인증 / RBAC 인가
- Global + Endpoint별 Rate Limiting (Redis Token Bucket)
- 트래픽 스파이크 시 대기열 서비스로 리다이렉트
- 요청 라우팅 (REST → gRPC)

### 2. Queue Service — 핵심 (Go)
**가상 대기열 (Virtual Waiting Room)**

이 프로젝트의 핵심 차별점. SeatGeek/인터파크가 실제로 사용하는 패턴.

```
사용자 접속 → 대기열 진입 (Redis ZADD + timestamp)
     ↓
순번 확인 (WebSocket으로 실시간 갱신)
     ↓
Leaky Bucket으로 N명/초 씩 입장 허용
     ↓
입장 토큰 발급 (JWT, TTL 10분)
     ↓
토큰으로 좌석 선택 + 결제 (10분 내)
     ↓
타임아웃 → 좌석 해제 + 다음 대기자 입장
```

- Redis Sorted Set으로 대기열 관리 (O(log N) 삽입/조회)
- Leaky Bucket 알고리즘으로 입장 속도 제어
- 공정성 보장: timestamp 기반 FIFO

### 3. Ticket Service (Go + gRPC)
- 이벤트/공연 CRUD
- **좌석 선점 (Distributed Lock)**
  - Redis `SET NX EX` 로 좌석별 10분 락
  - 락 해제: 결제 완료 or 타임아웃
- **재고 정합성**: Lua 스크립트로 atomic 감소
- PostgreSQL + sqlc

### 4. Payment Service (Go + gRPC)
- **멱등성 키 (Idempotency Key)**
  - 클라이언트가 고유 키 생성 → 서버에서 중복 체크
  - Redis에 키 저장 (TTL 24시간)
- 결제 시뮬레이션 (실제 PG 없이 상태 머신)
- 타임아웃: 10분 내 미결제 → 주문 취소 + 좌석 해제
- Saga 패턴: 결제 실패 → 보상 트랜잭션 (좌석 해제)

### 5. Notification Service (NestJS + Fastify + WebSocket)
- WebSocket으로 실시간 대기 순번 갱신
- Kafka/SQS 이벤트 구독
  - `queue.entered` → "입장 가능합니다!"
  - `payment.completed` → "예약이 확정되었습니다"
  - `payment.timeout` → "결제 시간이 만료되었습니다"

## Data Flow: 티켓 예약 전체 흐름

```
1. [User] → ALB → API Gateway: "BTS 콘서트 예약 페이지 접속"
2. API Gateway → Queue Service: 대기열 등록 (Redis ZADD)
3. Queue Service → Notification: WebSocket "현재 3,247번째입니다"
4. Queue Service (Leaky Bucket): 초당 50명 입장 허용
5. Queue Service → User: 입장 토큰 발급 (JWT, TTL=10분)
6. [User] → API Gateway (토큰 검증) → Ticket Service: 좌석 선택 (A열 5번)
7. Ticket Service: Redis 분산락 획득 (좌석 A-5, TTL=10분)
8. Ticket Service → Kafka[ticket.reserved]: 좌석 선점 이벤트
9. [User] → Payment Service: 결제 요청 (idempotency_key: "uuid-xxx")
10. Payment Service: 결제 처리 → Kafka[payment.completed]
11. Ticket Service ← Kafka[payment.completed]: 좌석 확정, 락 해제
12. Notification ← Kafka[payment.completed]: "예약이 확정되었습니다!"

[타임아웃 시나리오]
9'. 10분 경과, 미결제
10'. Ticket Service: TTL 만료 → 좌석 락 해제
11'. Queue Service: 다음 대기자에게 입장 토큰 발급
```

## Tech Stack Mapping

이 프로젝트가 학습 로드맵의 모든 Phase를 커버하는 이유:

| Phase | 기술 | GrabTicket에서의 역할 |
|-------|------|---------------------|
| **1** | Go + Gin + PostgreSQL + sqlc | API Gateway, 서비스 구현, DB |
| **2** | JWT + Redis + Docker + GitHub Actions | 인증, 캐시/락/Rate Limit, CI/CD |
| **3** | gRPC + Kafka/SQS + NestJS WebSocket | 서비스 간 통신, 이벤트 드리븐, 실시간 알림 |
| **4** | Terraform + EKS + ArgoCD | AWS 인프라, 배포 |
| **5** | OTel + Prometheus/Grafana + CloudWatch | 계측, 대시보드, 알림 |
| **6** | k6 | 10,000 VU 부하 테스트, 지표 측정 |
| **7** | 분산락 + Saga + 서킷브레이커 | 좌석 선점, 결제 보상, 장애 격리 |

## Key Metrics (k6로 측정)

| 지표 | 목표 | 시나리오 |
|------|------|---------|
| p95 latency | < 200ms | 대기열 진입 |
| p99 latency | < 500ms | 좌석 선점 + 결제 |
| RPS (대기열) | 10,000+ | 동시 접속 스파이크 |
| RPS (예약) | 500+ | Leaky Bucket 제어 하에 |
| Error rate | < 0.1% | 전체 흐름 |
| 좌석 이중 예약 | 0건 | 분산락 정합성 검증 |
| Cache hit rate | > 95% | 이벤트/좌석 정보 |
| DB connections | < pool 80% | 피크 트래픽 |

## Project Structure

```
grabticket/
├── cmd/server/              # 메인 엔트리포인트
├── internal/
│   ├── handler/             # HTTP/gRPC 핸들러
│   ├── service/             # 비즈니스 로직
│   │   ├── queue.go         # 가상 대기열 (Virtual Waiting Room)
│   │   ├── ticket.go        # 이벤트/좌석 관리
│   │   ├── payment.go       # 결제 + 멱등성
│   │   └── reservation.go   # 좌석 선점 + 분산락
│   ├── repository/          # DB 접근 (sqlc 생성 코드)
│   ├── model/               # 도메인 모델
│   ├── config/              # 환경 변수 로드
│   ├── middleware/           # 인증, Rate Limit, 로깅
│   └── queue/               # 대기열 엔진 (Redis Sorted Set + Leaky Bucket)
├── proto/                   # gRPC Protobuf 정의
├── migrations/              # PostgreSQL 마이그레이션
├── queries/                 # sqlc SQL 쿼리
├── api/                     # OpenAPI 스펙
├── deployments/
│   ├── docker/              # Dockerfile, docker-compose
│   ├── terraform/           # AWS 인프라 (VPC, EKS, RDS, ElastiCache, MSK)
│   ├── kubernetes/          # K8s manifests
│   └── github-actions/      # CI/CD 워크플로우
├── observability/
│   ├── otel/                # OTel Collector 설정
│   ├── prometheus/          # 메트릭 + 알림 규칙
│   ├── grafana/             # 대시보드 JSON
│   └── cloudwatch/          # AWS CloudWatch 설정
├── load-tests/              # k6 시나리오
├── docs/
│   ├── adr/                 # Architecture Decision Records
│   ├── blog/                # 블로그 포스트 초안
│   └── architecture/        # 시스템 설계 문서
└── notification-service/    # NestJS + Fastify + WebSocket (별도 Node.js 프로젝트)
```

## Interview-Ready Talking Points

### "대규모 트래픽을 어떻게 처리했나요?"

> 가상 대기열(Virtual Waiting Room) 패턴을 구현했습니다.
> Redis Sorted Set으로 대기 순번을 관리하고, Leaky Bucket 알고리즘으로
> 초당 N명씩 입장을 제어합니다. k6로 10,000 동시 사용자 테스트 시
> p99 latency 300ms, 에러율 0.05%를 달성했습니다.

### "좌석 이중 예약은 어떻게 방지했나요?"

> Redis SET NX EX로 좌석별 분산락을 걸고, TTL 10분으로 타임아웃을 설정합니다.
> 결제 완료 시 락을 해제하고 DB에 최종 확정합니다.
> Redlock의 한계(clock drift, 네트워크 파티션)를 인지하고 있으며,
> 최종 정합성은 PostgreSQL의 UNIQUE constraint로 보장합니다.

### "결제 실패 시 어떻게 처리하나요?"

> Saga 패턴(Choreography)으로 보상 트랜잭션을 구현했습니다.
> payment.failed 이벤트 → 좌석 락 해제 → 다음 대기자 입장.
> 멱등성 키로 결제 중복 방지하고, DLQ로 실패 이벤트를 별도 관리합니다.

### "관측은 어떻게 했나요?"

> OpenTelemetry로 전 서비스를 계측하고, Prometheus + Grafana 대시보드로
> p95/p99 latency, RPS, error rate, DB connections, cache hit rate를
> 실시간 모니터링합니다. SLO 99.9% 가용성 기준 에러 버짓을 관리합니다.

## Development Phases (within this project)

### Step 1: Core API (Week 1-2)
- Go 프로젝트 초기화 + Gin 라우터
- PostgreSQL 스키마 + sqlc
- 이벤트/좌석 CRUD API

### Step 2: Virtual Queue (Week 3-4) ← 핵심
- Redis Sorted Set 대기열
- Leaky Bucket 입장 제어
- 입장 토큰 발급 (JWT)

### Step 3: Reservation + Payment (Week 5-6)
- 좌석 분산락 (Redis)
- 결제 서비스 + 멱등성
- Saga 보상 트랜잭션

### Step 4: Event-Driven (Week 7-8)
- Kafka/SQS 이벤트 발행/구독
- Notification Service (NestJS WebSocket)
- docker-compose 전체 연동

### Step 5: Infrastructure (Week 9-10)
- Dockerfile + CI/CD (GitHub Actions)
- Terraform (VPC, EKS, RDS, ElastiCache)
- K8s 배포 + ArgoCD

### Step 6: Observability + Load Test (Week 11-12)
- OTel 계측 + Prometheus/Grafana
- CloudWatch 연동
- k6 부하 테스트 → 최적화 → 수치 확정

## References

- [SeatGeek Virtual Waiting Room Architecture](https://newsletter.systemdesign.one/p/virtual-waiting-room)
- [AWS Virtual Waiting Room Solution](https://docs.aws.amazon.com/solutions/latest/virtual-waiting-room-on-aws/architecture-overview.html)
- [Build a Virtual Waiting Room with DynamoDB at SeatGeek (AWS Blog)](https://aws.amazon.com/blogs/architecture/build-a-virtual-waiting-room-with-amazon-dynamodb-and-aws-lambda-at-seatgeek/)
- [Queue-it Virtual Waiting Room on AWS](https://aws.amazon.com/blogs/apn/how-to-manage-peak-traffic-on-aws-using-queue-its-virtual-waiting-room/)
- [Martin Kleppmann: Distributed Locking](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html)
