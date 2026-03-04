# Learning Roadmap

## Progress Tracker

> 총 예상 기간: 27-38주 (약 7-9개월)

### Phase 1: Foundations (4-6주)
- [ ] Go 언어 기초 (goroutine, channel, interface, error handling, generics)
- [ ] Gin/Echo REST API CRUD 구현
- [ ] PostgreSQL + sqlc (타입 안전 쿼리 생성)
- [ ] 테이블 드리븐 테스트 + TDD 워크플로우
- [ ] 블로그: Go로 첫 REST API 만들기
- [ ] 블로그: sqlc vs GORM 비교

### Phase 2: Production-Ready API (3-4주)
- [ ] JWT 인증 + Refresh Token 전략
- [ ] RBAC 인가 미들웨어
- [ ] Redis Cache-aside 패턴
- [ ] Rate Limiting (Token Bucket / Sliding Window)
- [ ] Dockerfile + docker-compose
- [ ] GitHub Actions CI/CD (lint → test → build → push)
- [ ] 블로그: JWT의 함정과 올바른 사용법
- [ ] 블로그: Redis 캐시 전략

### Phase 3: Microservices (6-8주)
- [ ] Protobuf 스키마 정의 + 코드 생성
- [ ] User Service (Go + gRPC)
- [ ] Product Service (Go + REST + gRPC)
- [ ] Order Service (Go + Kafka producer/consumer)
- [ ] Payment Service (Go + Idempotency key)
- [ ] Notification Service (Node.js/TS + WebSocket)
- [ ] API Gateway 구현
- [ ] docker-compose로 전체 서비스 로컬 실행
- [ ] 블로그: gRPC vs REST 실측 비교
- [ ] 블로그: Kafka 이벤트 드리븐 구현기

### Phase 4: Infrastructure (4-6주)
- [ ] Terraform VPC + 서브넷 + NAT
- [ ] Terraform EKS 클러스터
- [ ] Terraform RDS (Aurora PostgreSQL)
- [ ] Terraform ElastiCache (Redis)
- [ ] Terraform MSK (Kafka)
- [ ] Kubernetes Deployment/Service/Ingress/HPA
- [ ] Kustomize overlays (dev/staging/prod)
- [ ] ArgoCD GitOps 배포
- [ ] External Secrets Operator
- [ ] 블로그: Terraform으로 EKS 구축하기
- [ ] 블로그: ArgoCD GitOps 실전

### Phase 5: Observability (3-4주)
- [ ] Go 서비스에 OpenTelemetry SDK 통합
- [ ] OpenTelemetry Collector 설정
- [ ] Prometheus 메트릭 수집 + Grafana 대시보드
- [ ] CloudWatch Metrics + Dashboard (AWS 배포 시 병행)
- [ ] 핵심 지표 대시보드: p95/p99 latency, RPS, error rate, CPU/mem, DB connections, cache hit rate
- [ ] SLI/SLO 정의 + Alertmanager (또는 CloudWatch Alarms)
- [ ] Sentry 에러 추적 (옵션)
- [ ] 블로그: OpenTelemetry로 Go 마이크로서비스 계측하기
- [ ] 블로그: Prometheus vs CloudWatch 비교

### Phase 6: Performance (3-4주)
- [ ] k6 로드 테스트 시나리오 (평상시/피크/스파이크)
- [ ] DB 최적화 (인덱스, EXPLAIN ANALYZE, 커넥션 풀)
- [ ] Read Replica 구성 + 쿼리 라우팅
- [ ] 캐시 히트율 최적화 + 무효화 전략
- [ ] 용량 산정 (QPS → 서버 수 → 비용)
- [ ] 블로그: k6 대규모 트래픽 시뮬레이션
- [ ] 블로그: PostgreSQL 쿼리 최적화 실전

### Phase 7: Advanced (4-6주)
- [ ] Redis 분산락 (Redlock 알고리즘 + 한계)
- [ ] Saga 패턴 (Choreography vs Orchestration)
- [ ] 서킷브레이커 + 재시도 + 타임아웃
- [ ] 백프레셔 + 벌크헤드
- [ ] CQRS + Event Sourcing
- [ ] Lambda + API Gateway + DynamoDB (서버리스)
- [ ] 블로그: 분산 시스템의 현실

## Key Decisions Log

| 결정 | 선택 | 이유 |
|------|------|------|
| 메인 언어 | Go 1.26 | 동시성, 바이너리 배포, 마이크로서비스 최적 |
| 서브 언어 | Node.js (TS) | 실시간/WebSocket, 다언어 운영 경험 |
| DB 접근 | sqlc | Zero runtime overhead, 타입 안전, 성능 최우선 |
| API 프레임워크 | Gin (Phase 1) → Echo (Phase 3) | 둘 다 경험, Echo가 미들웨어 확장성 우수 |
| 메시징 | Kafka (MSK) | 이벤트 스트리밍 표준, 재처리 가능 |
| IaC | Terraform | 2026 사실상 표준, 멀티클라우드 |
| 컨테이너 오케스트레이션 | EKS | 에코시스템, 서비스 메시, Helm/ArgoCD |
| Observability | OTel + Prometheus + Grafana / CloudWatch | 오픈소스(메인) + AWS 관리형(병행) |
| 에러 추적 | Sentry (옵션) | 프로덕션 에러 수집/알림 |
| 핵심 지표 | p95/p99, RPS, error rate, CPU/mem, DB conn, cache hit | 트래픽 "증명"용 필수 |
| Node.js 프레임워크 | NestJS + Fastify adapter | 구조(NestJS) + 성능(Fastify) 하이브리드 |
| AWS 서비스 | ALB, RDS, ElastiCache, ECR, S3, CloudFront, CloudWatch, SSM/Secrets Manager, Route53 | 실무 필수 세트 |
