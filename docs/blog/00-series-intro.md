# 블로그 시리즈: 대규모 트래픽 백엔드 구축기

> Go + Kubernetes + AWS로 이커머스 플랫폼을 처음부터 끝까지 구축하며 배운 것들

## 시리즈 개요

이 시리즈는 백엔드 엔지니어가 "대규모 트래픽"을 직접 다뤄보며 성장하는 과정을 기록합니다.

단순히 기술을 나열하는 것이 아니라:
- **왜** 이 기술을 선택했는지 (의사결정 과정)
- **어떻게** 구현했는지 (코드 + 아키텍처)
- **무엇을** 배웠는지 (삽질 기록 + 벤치마크 수치)

## 기술 스택 (2026 기준)

- **Language**: Go 1.26 (메인) + Node.js TypeScript (서브)
- **API**: Gin/Echo + gRPC + REST
- **Database**: PostgreSQL (Aurora) + Redis + OpenSearch
- **Messaging**: Kafka (MSK) + SQS/SNS + EventBridge
- **Infrastructure**: Docker + EKS + Terraform + ArgoCD
- **Observability**: OpenTelemetry + Prometheus + Grafana + Loki + Tempo

## 목차 (예정)

### Phase 1: 기초
1. Go로 첫 REST API 만들기 — Gin 프레임워크와 프로젝트 구조
2. sqlc vs GORM — Go에서 DB 접근, 어떤 것을 선택할까?

### Phase 2: 프로덕션 레벨
3. JWT의 함정과 올바른 사용법 — Access Token, Refresh Token 전략
4. Redis 캐시 전략 — Cache-aside부터 Rate Limiting까지

### Phase 3: 마이크로서비스
5. gRPC vs REST 실측 비교 — 벤치마크와 트레이드오프
6. Kafka 이벤트 드리븐 아키텍처 구현기 — 주문→결제→알림 파이프라인

### Phase 4: 인프라
7. Terraform으로 EKS 클러스터 구축하기 — 모듈 설계부터 배포까지
8. ArgoCD GitOps 실전 — Git push만으로 배포하기

### Phase 5: 관측
9. OpenTelemetry로 Go 마이크로서비스 계측하기 — 메트릭, 트레이스, 로그 통합

### Phase 6: 성능
10. k6로 대규모 트래픽 시뮬레이션 — 10,000 RPS 도전기
11. PostgreSQL 쿼리 최적화 실전 — EXPLAIN ANALYZE 읽는 법

### Phase 7: 고급
12. 분산 시스템의 현실 — 분산락, Saga, 서킷브레이커

## 대상 독자

- 백엔드 주니어 → 미드레벨로 성장하고 싶은 개발자
- "대규모 트래픽" 경험을 만들고 싶은 개발자
- Java/Spring 외의 기술스택을 탐색하는 개발자
