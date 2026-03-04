# ADR-001: 가상 대기열(Virtual Waiting Room) 도입

## Status
Accepted

## Context
티켓 오픈 시 수만 명이 동시 접속하면 서버가 과부하된다.
일반적인 수평 확장만으로는 비용 대비 효과가 낮고, 공정성도 보장할 수 없다.

## Options

### A) 단순 수평 확장 (Auto Scaling)
- Pod/서버 수를 늘려서 처리
- 장점: 단순함
- 단점: 비용 폭증, 스케일아웃 시간(수분) 동안 장애, 공정성 미보장

### B) CDN + Edge에서 트래픽 흡수
- CloudFront + Lambda@Edge로 정적 대기 페이지 서빙
- 장점: 서버 부하 최소
- 단점: 동적 대기 순번 제공 어려움

### C) 가상 대기열 (Virtual Waiting Room) ← 선택
- Redis Sorted Set으로 대기열 관리
- Leaky Bucket으로 입장 속도 제어
- WebSocket으로 실시간 순번 갱신

## Decision
**Option C: 가상 대기열**을 선택한다.

## Rationale
1. **비용 효율**: 서버 확장 없이 10만 동시 접속 처리 가능 (Redis만 스케일)
2. **공정성**: timestamp 기반 FIFO, 새로고침해도 순번 유지
3. **사용자 경험**: 실시간 순번 + 예상 대기시간 표시
4. **실무 검증**: SeatGeek, Queue-it, AWS Virtual Waiting Room이 동일 패턴 사용
5. **학습 가치**: Redis 자료구조, 분산 시스템, 실시간 통신 모두 커버

## Consequences
- Redis 의존도가 높아짐 → ElastiCache Multi-AZ로 가용성 확보
- WebSocket 서버 별도 필요 → NestJS notification-service로 분리
- 대기열 서비스 장애 시 전체 예약 불가 → 헬스체크 + 서킷브레이커
