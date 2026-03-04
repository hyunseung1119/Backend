# Backend Engineering Mastery (2026)

> Go + Node.js(TS) 기반 대규모 트래픽 처리 백엔드 & 인프라 학습 레포지토리

## Tech Stack

| Layer | Primary | Secondary |
|-------|---------|-----------|
| **Language** | Go 1.26 | Node.js (TypeScript), Python (FastAPI), Bash |
| **API Framework** | Gin / Echo + gRPC (grpc-go) | NestJS + Fastify adapter |
| **Database** | PostgreSQL (Aurora) + sqlc | Redis (ElastiCache), OpenSearch |
| **Messaging** | Kafka (MSK) | SQS/SNS, EventBridge |
| **Container** | Docker + Kubernetes (EKS) | ECS/Fargate (비교용) |
| **IaC** | Terraform + Terragrunt | Helm, Kustomize, ArgoCD |
| **CI/CD** | GitHub Actions | ArgoCD (GitOps) |
| **Observability** | OpenTelemetry + Prometheus + Grafana | CloudWatch (AWS 대안), Sentry (에러 추적, 옵션) |
| **Load Test** | k6 | - |
| **AWS Core** | ALB, RDS, ElastiCache, ECR, S3, CloudFront | CloudWatch, SSM Parameter Store / Secrets Manager, Route53 |

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                      CloudFront (CDN)                       │
├─────────────────────────────────────────────────────────────┤
│                   ALB / API Gateway                         │
├──────────┬──────────┬──────────┬──────────┬────────────────┤
│  User    │ Product  │  Order   │ Payment  │  Notification  │
│  Service │ Service  │  Service │ Service  │  Service       │
│  (Go)    │ (Go)     │  (Go)    │ (Go)     │  (Node.js/TS)  │
│  gRPC    │ REST+gRPC│  Kafka   │ Kafka    │  WebSocket     │
├──────────┴──────────┴──────────┴──────────┴────────────────┤
│              Kafka (MSK) / SQS / EventBridge               │
├──────────┬──────────┬──────────┬───────────────────────────┤
│ Postgres │  Redis   │OpenSearch│  S3 + CloudFront          │
│ (Aurora) │(ElastiC) │          │                           │
├──────────┴──────────┴──────────┴───────────────────────────┤
│  EKS (Kubernetes) + Terraform + ArgoCD (GitOps)            │
├─────────────────────────────────────────────────────────────┤
│  OpenTelemetry → Prometheus + Grafana (or CloudWatch)      │
│  Sentry (에러 추적) │ SSM/Secrets Manager │ ECR │ Route53  │
├─────────────────────────────────────────────────────────────┤
│  k6 부하 테스트 → p95/p99, RPS, error rate, cache hit rate │
└─────────────────────────────────────────────────────────────┘
```

## Learning Phases

### Phase 1: Foundations (4-6주)
Go 언어 기초 → REST API (Gin/Echo) → PostgreSQL + sqlc → TDD (테이블 드리븐 테스트)

### Phase 2: Production-Ready API (3-4주)
JWT + OAuth2/OIDC → Redis 캐시/Rate Limiting → Docker → GitHub Actions CI/CD

### Phase 3: Microservices (6-8주)
gRPC 서비스 통신 → Kafka 이벤트 드리븐 → API Gateway → Idempotency → WebSocket (Node.js)

### Phase 4: Infrastructure (4-6주)
Terraform (VPC/EKS/RDS/MSK) → Kubernetes 배포 → ArgoCD GitOps → Secrets 관리

### Phase 5: Observability (3-4주)
OpenTelemetry 계측 → Prometheus/Grafana (또는 CloudWatch) → Sentry 에러 추적 → SLI/SLO + 핵심 지표 (p95/p99, RPS, error rate, CPU/mem, DB conn, cache hit rate)

### Phase 6: Performance (3-4주)
k6 로드 테스트 → DB 최적화 (인덱스/실행계획) → 캐시 전략 → 용량 산정

### Phase 7: Advanced (4-6주)
분산락 (Redlock 한계) → Saga 패턴 → 서킷브레이커/백프레셔 → CQRS/Event Sourcing → Serverless

## Project Theme

**대규모 트래픽을 처리하는 이커머스 플랫폼** — 실무에서 가장 자주 마주하는 도메인으로, 모든 기술스택을 자연스럽게 적용

## Blog Posts

각 Phase별 학습 내용을 블로그 포스트로 정리 → `docs/blog/` 디렉터리에 초안 작성

| Phase | 예정 포스트 |
|-------|------------|
| 1 | Go로 첫 REST API 만들기, sqlc vs GORM 비교 |
| 2 | JWT의 함정과 올바른 사용법, Redis 캐시 전략 |
| 3 | gRPC vs REST 실측 비교, Kafka 이벤트 드리븐 구현기 |
| 4 | Terraform으로 EKS 구축하기, ArgoCD GitOps 실전 |
| 5 | OpenTelemetry로 Go 마이크로서비스 계측하기, Prometheus vs CloudWatch 비교 |
| 6 | k6 대규모 트래픽 시뮬레이션, PostgreSQL 쿼리 최적화 |
| 7 | 분산 시스템의 현실: 분산락부터 Saga까지 |

## Directory Structure

```
Backend/
├── docs/                        # 학습 노트, ADR, 블로그 초안
│   ├── blog/                   # 블로그 포스트 초안
│   ├── adr/                    # Architecture Decision Records
│   └── system-design/          # 시스템 설계 문서
├── phase-1-foundations/         # Go + REST API + PostgreSQL
├── phase-2-production-api/      # 인증/인가 + Redis + Docker
├── phase-3-microservices/       # gRPC + Kafka + 마이크로서비스
├── phase-4-infrastructure/      # Terraform + K8s + AWS
├── phase-5-observability/       # 모니터링 + 로깅 + 트레이싱
├── phase-6-performance/         # 성능 최적화 + 로드 테스트
├── phase-7-advanced/            # 고급 분산 시스템 패턴
├── final-project/grabticket/    # 🎯 파이널 프로젝트: 실시간 대기열 티켓 예약
└── scripts/                     # 유틸리티 스크립트
```

## Final Project: GrabTicket

**실시간 대기열 기반 티켓 예약 플랫폼** — Phase 1-7의 모든 기술을 하나의 프로덕션급 서비스로 통합

- 가상 대기열 (Virtual Waiting Room) — SeatGeek/인터파크 실제 패턴
- Redis 분산락으로 좌석 이중 예약 0건 보장
- Kafka 이벤트 드리븐 + Saga 패턴 보상 트랜잭션
- k6로 10,000 VU 부하 테스트 → p99 < 500ms 목표
- 상세: [`final-project/grabticket/README.md`](final-project/grabticket/README.md)

## Getting Started

```bash
# Phase 1부터 시작
cd phase-1-foundations/01-go-fundamentals

# Go 설치 확인
go version  # Go 1.26+

# 각 Phase 디렉터리의 README.md를 따라 진행
```

## References

- [Backend Developer Roadmap 2026](https://roadmap.sh/backend)
- [System Design Guide 2026](https://dev.to/fahimulhaq/complete-guide-to-system-design-oc7)
- [Go gRPC Production Best Practices](https://dasroot.net/posts/2026/02/grpc-services-go-basics-production/)
- [OpenTelemetry + Grafana 2026](https://grafana.com/blog/2026-observability-trends-predictions-from-grafana-labs-unified-intelligent-and-open/)
- [Terraform IaC 2026 Guide](https://calmops.com/devops/terraform-infrastructure-as-code-2026-complete-guide/)
