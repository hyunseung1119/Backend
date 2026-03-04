# Phase 2: Production-Ready API

> 인증/인가 + Redis 캐시 + Docker + CI/CD

## 학습 목표

1. JWT + Refresh Token + OAuth2/OIDC 인증 구현
2. RBAC 인가 미들웨어
3. Redis 캐시 전략 (Cache-aside, Write-through)
4. Rate Limiting (Token Bucket / Sliding Window)
5. Docker 컨테이너화 + docker-compose
6. GitHub Actions CI/CD 파이프라인

## 디렉터리 구조

```
phase-2-production-api/
├── 01-auth/
│   ├── jwt/               # JWT 발급/검증, Refresh Token
│   ├── oauth2/            # OAuth2/OIDC 연동 (Google, GitHub)
│   ├── middleware/         # 인증/인가 미들웨어
│   └── rbac/              # Role-Based Access Control
├── 02-redis-cache/
│   ├── cache/             # Cache-aside 패턴 구현
│   ├── ratelimit/         # Rate Limiting (Token Bucket)
│   └── session/           # 세션 스토어
├── 03-docker/
│   ├── Dockerfile         # 멀티스테이지 빌드
│   ├── docker-compose.yml # 로컬 개발 환경
│   └── .dockerignore
└── 04-ci-cd/
    └── .github/workflows/ # GitHub Actions
```

## 핵심 주제

### JWT 보안 주의사항
- Access Token은 짧게 (15분), Refresh Token은 길게 (7일)
- Refresh Token은 DB/Redis에 저장, 로그아웃 시 무효화
- JWT에 민감 정보 넣지 말 것 (base64 디코딩 가능)
- `alg: none` 공격 방어 (알고리즘 고정)

### Redis 캐시 패턴
- **Cache-aside**: 읽기 시 캐시 확인 → miss면 DB 조회 → 캐시 저장
- **Write-through**: 쓰기 시 캐시 + DB 동시 업데이트
- **Cache invalidation**: TTL + 이벤트 기반 무효화

### Rate Limiting
- **Token Bucket**: 버스트 허용, 평균 속도 제한
- **Sliding Window**: 정확한 시간 윈도우 기반
- Redis INCR + EXPIRE 조합으로 구현

## 참고 자료
- [OWASP JWT Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_for_Java_Cheat_Sheet.html)
- [Redis Patterns](https://redis.io/docs/manual/patterns/)
