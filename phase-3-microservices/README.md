# Phase 3: Microservices

> gRPC + Kafka + 이벤트 드리븐 + API Gateway

## 학습 목표

1. Protobuf 스키마 설계 + gRPC 서비스 구현
2. Kafka 기반 이벤트 드리븐 아키텍처
3. Idempotency key 패턴 (결제 서비스)
4. API Gateway 패턴
5. 다언어 서비스 운영 (Go + Node.js/TS)

## 서비스 목록

| Service | Language | Protocol | DB | 역할 |
|---------|----------|----------|------|------|
| user-service | Go | gRPC | PostgreSQL | 회원가입, 로그인, 프로필 |
| product-service | Go | REST + gRPC | PostgreSQL | 상품 CRUD, 검색 |
| order-service | Go | gRPC + Kafka | PostgreSQL | 주문 생성/상태 |
| payment-service | Go | gRPC + Kafka | PostgreSQL | 결제, 멱등성 |
| notification-service | Node.js (TS) | WebSocket + Kafka | Redis | 실시간 알림 |
| api-gateway | Go | REST → gRPC | - | 라우팅, 인증 |

## 핵심 개념

### gRPC
- HTTP/2 기반, Protobuf 직렬화
- Unary / Server streaming / Client streaming / Bidirectional
- 내부 서비스 간 통신에 최적 (REST 대비 2-5x 성능)

### Kafka 이벤트 패턴
- **at-least-once delivery**: 기본 보장, consumer는 멱등 처리 필수
- **Idempotency key**: 결제 중복 방지 (요청마다 고유 키)
- **DLQ (Dead Letter Queue)**: 처리 실패 메시지 별도 보관
- **Consumer Group**: 파티션 기반 수평 확장

### API Gateway 역할
- 라우팅: REST → 적절한 gRPC 서비스
- 인증: JWT 검증 (서비스에 전파)
- Rate Limiting: 글로벌 + 엔드포인트별
- 로깅, 트레이싱 ID 주입

## docker-compose 로컬 환경

```yaml
# 전체 서비스 + Kafka + PostgreSQL + Redis 로컬 실행
docker-compose up -d
```

## 참고 자료
- [gRPC Go Quick Start](https://grpc.io/docs/languages/go/quickstart/)
- [Kafka Fundamentals](https://kafka.apache.org/documentation/)
- [Manning: gRPC Microservices in Go](https://www.manning.com/books/grpc-microservices-in-go)
