# ADR-001: 메인 언어로 Go 선택

## Status
Accepted

## Context
대규모 트래픽을 처리하는 백엔드 시스템 학습을 위한 메인 언어 선택이 필요하다.
후보: Go, Node.js(TS), Python(FastAPI), Rust

## Decision
**Go 1.26**을 메인 언어로 선택한다.

## Rationale

### Go를 선택한 이유
1. **동시성**: goroutine + channel로 수만 개의 동시 연결을 저비용으로 처리
2. **성능**: 컴파일 언어, GC 최적화 (Go 1.26 Green Tea GC 기본 활성화)
3. **운영 친화**: 단일 바이너리 배포, 빠른 빌드, 낮은 메모리 사용
4. **마이크로서비스 생태계**: gRPC-go, OTel SDK, Prometheus client 모두 1급 지원
5. **채용 시장**: 2026년 마이크로서비스/인프라 분야에서 수요 급증

### 탈락 이유
- **Rust**: 학습 비용 대비 ROI가 낮음 (borrow checker, lifetime)
- **Java**: 학습 목표에서 제외 (Spring Boot 생태계는 별도 영역)

### 서브 언어
- **Node.js (TypeScript)**: Notification Service (WebSocket/실시간)에 사용
- **Python (FastAPI)**: Phase 7에서 ML 연계 서비스로 추가 가능

## Consequences
- Go의 에러 핸들링 보일러플레이트 (`if err != nil`) 감수
- 제네릭 활용 범위가 다른 언어 대비 제한적 (Go 1.26에서 개선됨)
- Node.js 개발자라면 Go 학습에 2-3주 투자 필요
