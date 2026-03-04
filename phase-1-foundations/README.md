# Phase 1: Foundations

> Go 언어 기초 → REST API → PostgreSQL → TDD

## 학습 목표

1. Go 1.26 핵심 문법과 동시성 모델 이해
2. HTTP 서버 + REST API 설계/구현
3. PostgreSQL + sqlc로 타입 안전한 DB 접근
4. 테이블 드리븐 테스트 패턴으로 TDD

## 사전 준비

```bash
# Go 설치 (1.26+)
# https://go.dev/dl/

go version
# go version go1.26.x ...

# PostgreSQL 설치 (또는 Docker)
docker run -d --name postgres \
  -e POSTGRES_USER=dev \
  -e POSTGRES_PASSWORD=devpass \
  -e POSTGRES_DB=ecommerce \
  -p 5432:5432 \
  postgres:17

# sqlc 설치
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

## 디렉터리 구조

```
phase-1-foundations/
├── 01-go-fundamentals/    # Go 언어 기초 연습
│   ├── basics/            # 변수, 함수, 구조체, 인터페이스
│   ├── concurrency/       # goroutine, channel, select, sync
│   ├── generics/          # 제네릭 (Go 1.26)
│   └── errors/            # 에러 핸들링 패턴, Result 타입
├── 02-rest-api/           # REST API 구현
│   ├── cmd/server/        # 메인 엔트리포인트
│   ├── internal/
│   │   ├── handler/       # HTTP 핸들러
│   │   ├── service/       # 비즈니스 로직
│   │   ├── model/         # 도메인 모델
│   │   └── config/        # 설정 로드
│   └── go.mod
├── 03-database/           # DB 연동
│   ├── migrations/        # SQL 마이그레이션
│   ├── queries/           # sqlc 쿼리 파일
│   ├── sqlc.yaml          # sqlc 설정
│   └── db/                # 생성된 코드
└── 04-testing/            # 테스트
    ├── unit/              # 유닛 테스트
    ├── integration/       # 통합 테스트 (DB 포함)
    └── testutil/          # 테스트 헬퍼
```

## 주차별 계획

### Week 1-2: Go Fundamentals
- [ ] 변수, 타입, 함수, 구조체
- [ ] 인터페이스와 다형성
- [ ] goroutine + channel 기초
- [ ] select, sync.WaitGroup, sync.Mutex
- [ ] 에러 핸들링 (`error` 인터페이스, `errors.Is/As`, `fmt.Errorf %w`)
- [ ] 제네릭 기초 (Go 1.26 자기참조 제네릭 포함)

### Week 3-4: REST API
- [ ] `net/http` 기본 서버
- [ ] Gin 또는 Echo 프레임워크로 전환
- [ ] 라우팅, 미들웨어 (로깅, CORS, Recovery)
- [ ] 요청 검증 (validator)
- [ ] 구조화된 에러 응답 (RFC 9457 Problem Details)
- [ ] Graceful shutdown

### Week 5: Database
- [ ] PostgreSQL 기본 (CREATE TABLE, INDEX, CONSTRAINT)
- [ ] golang-migrate로 마이그레이션 관리
- [ ] sqlc로 쿼리 작성 → Go 코드 생성
- [ ] 트랜잭션 처리
- [ ] 커넥션 풀 설정

### Week 6: Testing + 통합
- [ ] 테이블 드리븐 테스트 작성
- [ ] httptest로 API 테스트
- [ ] testcontainers-go로 DB 통합 테스트
- [ ] 커버리지 80%+ 달성
- [ ] 전체 통합 + 리팩토링

## 핵심 개념 정리

### Go 프로젝트 레이아웃
```
cmd/           # 엔트리포인트 (main.go)
internal/      # 외부 import 불가능한 내부 코드
  handler/     # HTTP 핸들러 (Imperative Shell)
  service/     # 비즈니스 로직 (Functional Core)
  repository/  # DB 접근 (sqlc 생성 코드 래핑)
  model/       # 도메인 모델
  config/      # 환경 변수 로드
pkg/           # 외부 공유 가능한 라이브러리 (필요시)
```

### sqlc 워크플로우
```
1. SQL 마이그레이션 작성 (migrations/*.sql)
2. 쿼리 작성 (queries/*.sql)
3. sqlc generate → Go 코드 생성
4. 생성된 Querier 인터페이스를 서비스에서 사용
```

## 참고 자료

- [Go 공식 투어](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go 1.26 Release Notes](https://go.dev/doc/go1.26)
- [sqlc 공식 문서](https://docs.sqlc.dev/)
- [Gin Web Framework](https://gin-gonic.com/docs/)
