# Phase 7: Advanced Patterns

> 분산 시스템 패턴 — 시니어 레벨 주제

## 학습 목표

1. Redis 분산락 (Redlock 알고리즘 + 현실적 한계)
2. Saga 패턴 (Choreography vs Orchestration)
3. 서킷브레이커 + 재시도 + 타임아웃 (재시도 폭탄 방지)
4. 백프레셔 + 벌크헤드
5. CQRS + Event Sourcing
6. 서버리스 비교 (Lambda + DynamoDB)

## 주제별 핵심

### 분산락 (distributed-lock/)
- Redis `SET NX EX` 기본 락
- Redlock 알고리즘 (Martin Kleppmann 비판 포함)
- 대안: ZooKeeper, etcd (K8s 환경에서)
- **핵심 교훈**: 분산 환경에서 완벽한 락은 없다

### Saga 패턴 (saga-pattern/)
```
Choreography (이벤트 기반):
  Order → [order.created] → Payment → [payment.done] → Notification
  ← [payment.failed] ← (보상 트랜잭션)

Orchestration (오케스트레이터):
  Saga Orchestrator → Order → Payment → Notification
  ← rollback ← rollback (실패 시)
```
- Choreography: 느슨한 결합, 복잡한 추적
- Orchestration: 중앙 제어, 명확한 흐름

### 서킷브레이커 (circuit-breaker/)
```
Closed → (실패 임계치 초과) → Open → (타임아웃 후) → Half-Open
  ↑                                                        ↓
  └──────────── (성공) ←───────────────────────────────────┘
```
- 재시도 폭탄 방지: exponential backoff + jitter
- 타임아웃 계층: client > gateway > service

### CQRS + Event Sourcing (cqrs-event-sourcing/)
- Command와 Query 모델 분리
- Event Store: 모든 상태 변경을 이벤트로 저장
- Projection: 이벤트 → 읽기 모델 구축

### 서버리스 (serverless/)
- Lambda + API Gateway + DynamoDB
- Cold start 문제와 해결법
- 비용 비교: EKS vs Lambda (트래픽 패턴별)

## 참고 자료
- [Martin Kleppmann: How to do distributed locking](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html)
- [Microservices Patterns (Chris Richardson)](https://microservices.io/patterns/)
- [Release It! (Michael Nygard)](https://pragprog.com/titles/mnee2/release-it-second-edition/)
