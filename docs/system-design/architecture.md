# System Architecture: E-Commerce Platform

## Overview

대규모 트래픽을 처리하는 이커머스 플랫폼. 각 Phase에서 점진적으로 복잡도를 높여가며 구현한다.

## Domain Model

```
User ──┐
       ├── Product Catalog (검색, 필터링, 상세)
       ├── Cart (장바구니 추가/수정/삭제)
       ├── Order (주문 생성, 상태 추적)
       ├── Payment (결제 처리, 환불)
       └── Notification (주문 확인, 배송 알림)
```

## Service Architecture

### 서비스 경계 (Bounded Context)

| Service | Language | Protocol | DB | 역할 |
|---------|----------|----------|------|------|
| user-service | Go | gRPC | PostgreSQL | 회원가입, 로그인, 프로필 |
| product-service | Go | REST + gRPC | PostgreSQL + OpenSearch | 상품 CRUD, 검색 |
| order-service | Go | gRPC + Kafka | PostgreSQL | 주문 생성, 상태 관리 |
| payment-service | Go | gRPC + Kafka | PostgreSQL | 결제 처리, 멱등성 보장 |
| notification-service | Node.js (TS) | WebSocket + Kafka | Redis | 실시간 알림, 이메일 |

### 통신 패턴

```
[Client] → REST → [API Gateway] → gRPC → [Services]
                                     ↓
                               [Kafka Topics]
                                     ↓
                        [Consumer Services (async)]
```

- **동기 (gRPC)**: 사용자 요청-응답이 필요한 경우 (로그인, 상품 조회)
- **비동기 (Kafka)**: 이벤트 기반 처리 (주문→결제→알림)
- **REST**: 외부 클라이언트 → API Gateway

### Kafka Topics

| Topic | Producer | Consumer | 용도 |
|-------|----------|----------|------|
| order.created | order-service | payment-service | 주문 생성 이벤트 |
| payment.completed | payment-service | order-service, notification | 결제 완료 |
| payment.failed | payment-service | order-service, notification | 결제 실패 |
| order.status.changed | order-service | notification-service | 상태 변경 알림 |

## Data Flow: 주문 처리

```
1. Client → API GW → order-service: 주문 생성 (gRPC)
2. order-service → Kafka[order.created]: 이벤트 발행
3. payment-service ← Kafka[order.created]: 결제 처리
4. payment-service → Kafka[payment.completed]: 결제 완료
5. order-service ← Kafka[payment.completed]: 주문 상태 업데이트
6. notification-service ← Kafka[payment.completed]: 알림 발송
7. notification-service → Client: WebSocket 실시간 알림
```

## Infrastructure

```
AWS Region (ap-northeast-2)
├── VPC (10.0.0.0/16)
│   ├── Public Subnets (10.0.1.0/24, 10.0.2.0/24)
│   │   ├── ALB (Internet-facing, L7 로드밸런싱)
│   │   └── NAT Gateway
│   ├── Private Subnets (10.0.10.0/24, 10.0.20.0/24)
│   │   ├── EKS Worker Nodes
│   │   ├── RDS PostgreSQL - Multi-AZ
│   │   └── ElastiCache (Redis Cluster)
│   └── Isolated Subnets (10.0.100.0/24, 10.0.200.0/24)
│       └── MSK (Kafka)
│
├── Traffic & CDN
│   ├── Route53 (DNS)
│   ├── CloudFront (CDN, 정적 캐싱)
│   └── S3 (정적 에셋, 백업)
│
├── Container & Deploy
│   ├── ECR (Container Registry)
│   └── GitHub Actions → ECR → EKS (CI/CD)
│
├── Observability
│   ├── CloudWatch (Metrics, Logs, Alarms) — AWS 기본
│   ├── Prometheus + Grafana (자체 구축, 메인)
│   └── Sentry (에러 추적, 옵션)
│
└── Security & Config
    ├── SSM Parameter Store (설정값)
    ├── Secrets Manager (시크릿)
    └── IAM (권한, IRSA)
```

### AWS 필수 서비스 체크리스트

| 서비스 | 용도 | Phase |
|--------|------|-------|
| **ALB** | L7 로드밸런싱, Health check | Phase 4 |
| **RDS** (PostgreSQL) | 메인 DB, Multi-AZ | Phase 4 |
| **ElastiCache** (Redis) | 캐시, 세션, Rate limit | Phase 4 |
| **S3** | 정적 에셋, 백업, Terraform state | Phase 4 |
| **CloudFront** | CDN, S3 앞단 캐싱 | Phase 4 |
| **ECR** | Docker 이미지 저장소 | Phase 2 (CI/CD) |
| **CloudWatch** | 로그, 메트릭, 대시보드, 알림 | Phase 5 |
| **SSM Parameter Store** | 설정값 (비밀이 아닌 것) | Phase 4 |
| **Secrets Manager** | 시크릿 (DB 비밀번호, API 키) | Phase 4 |
| **Route53** | DNS (옵션, 커스텀 도메인) | Phase 4 |
| **SQS/SNS** | 비동기 큐/팬아웃 | Phase 3 |

## Scaling Strategy

| 구성요소 | 전략 | 목표 |
|----------|------|------|
| API Gateway | HPA (CPU/RPS 기반) | < 100ms p99 |
| Go Services | HPA + PDB | 수평 확장, 무중단 |
| PostgreSQL | Read Replica + 커넥션 풀 | 10K QPS |
| Redis | Cluster Mode | < 1ms p99 |
| Kafka | Partition 수평 확장 | 100K msg/s |

## 트래픽 목표 (Phase 6에서 검증)

### SLI/SLO

| SLI | SLO | 에러 버짓 (30일) |
|-----|-----|-----------------|
| 가용성 (성공 요청 비율) | 99.9% | 43.2분 다운타임 |
| 지연시간 (p99 < 500ms) | 99.5% | 0.5% 요청 초과 허용 |
| 에러율 (5xx < 0.1%) | 99.9% | 월 ~4300건 (430만 요청 기준) |

### 핵심 지표 (k6로 측정)

| 지표 | 목표 | 측정 방법 |
|------|------|----------|
| **p95 latency** | < 200ms | k6 + OTel histogram |
| **p99 latency** | < 500ms | k6 + OTel histogram |
| **RPS** (읽기) | 10,000+ | k6 scenario |
| **RPS** (쓰기) | 1,000+ | k6 scenario |
| **Error rate** | < 0.1% | `5xx / total` |
| **CPU usage** | < 70% avg | CloudWatch / Prometheus |
| **Memory usage** | < 80% avg | CloudWatch / Prometheus |
| **DB connections** | < pool max 80% | `pg_stat_activity` |
| **Cache hit rate** | > 90% | Redis INFO `keyspace_hits` |
| 동시 사용자 | 10,000+ | k6 VUs |
