# ADR-002: Go DB 접근 방식으로 sqlc 선택

## Status
Accepted

## Context
Go에서 PostgreSQL 접근 방식을 선택해야 한다.
후보: GORM, Ent, sqlc, Bun, database/sql (raw)

## Decision
**sqlc**를 메인으로 사용한다. 프로토타이핑이나 빠른 실험에는 GORM을 허용한다.

## Rationale

### 비교 (2026 기준)

| 기준 | sqlc | GORM | Ent |
|------|------|------|-----|
| 성능 | raw SQL 동등 | 리플렉션 오버헤드 | 생성 코드, 리플렉션 없음 |
| 타입 안전성 | 컴파일 타임 | 런타임 | 컴파일 타임 |
| SQL 제어 | 완전한 제어 | 추상화됨 | 부분 제어 |
| 학습 가치 | SQL 실력 향상 | ORM 패턴 학습 | 스키마 설계 학습 |
| N+1 문제 | 불가능 (직접 작성) | 발생 가능 | 부분 방지 |

### sqlc를 선택한 이유
1. **Zero runtime overhead**: 생성된 코드가 database/sql 직접 호출
2. **SQL 실력 향상**: ORM에 의존하지 않고 실제 SQL 작성 능력 배양
3. **타입 안전성**: SQL → Go 타입 자동 생성, 컴파일 타임 검증
4. **실무 관련성**: 대규모 시스템에서 ORM 추상화는 오히려 방해

## Consequences
- SQL을 직접 작성해야 하므로 초기 러닝커브 존재
- 마이그레이션 도구 별도 필요 (golang-migrate 사용)
- 복잡한 동적 쿼리는 별도 처리 필요
