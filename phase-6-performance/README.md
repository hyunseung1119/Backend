# Phase 6: Performance

> 로드 테스트 + DB 최적화 + 캐시 전략 + 용량 산정

## 학습 목표

1. k6로 다양한 로드 테스트 시나리오 실행
2. PostgreSQL 쿼리 최적화 (인덱스, EXPLAIN ANALYZE)
3. 커넥션 풀 + Read Replica 활용
4. 캐시 히트율 최적화 + 무효화 전략
5. 용량 산정 (QPS → 인프라 → 비용)

## 로드 테스트 시나리오 (k6)

| 시나리오 | VUs | Duration | 목적 |
|----------|-----|----------|------|
| Smoke | 1-5 | 1분 | 기본 동작 검증 |
| Average | 50 | 10분 | 평상시 트래픽 |
| Stress | 200 → 500 | 20분 | 한계점 파악 |
| Spike | 10 → 1000 → 10 | 5분 | 급증 대응 |
| Soak | 100 | 2시간 | 메모리 누수 탐지 |

## DB 최적화 체크리스트

- [ ] EXPLAIN ANALYZE로 실행 계획 분석
- [ ] 적절한 인덱스 추가 (B-tree, GIN, 복합)
- [ ] N+1 쿼리 제거
- [ ] 커넥션 풀 설정 (PgBouncer)
- [ ] Read Replica 쿼리 라우팅
- [ ] 파티셔닝 (시간 기반)

## 용량 산정 공식

```
일일 활성 사용자 (DAU): 100,000
피크 배수: 3x
평균 요청/사용자: 20/일

평균 QPS = 100,000 × 20 / 86,400 ≈ 23 QPS
피크 QPS = 23 × 3 ≈ 70 QPS
안전 마진 (3x) = 210 QPS → 서버 수 계산
```

## 참고 자료
- [k6 Documentation](https://k6.io/docs/)
- [PostgreSQL EXPLAIN](https://www.postgresql.org/docs/current/using-explain.html)
- [Use The Index, Luke](https://use-the-index-luke.com/)
