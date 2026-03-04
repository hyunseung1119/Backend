# Phase 5: Observability

> OpenTelemetry + Prometheus + Grafana + Loki + Tempo

## 학습 목표

1. Go 서비스에 OpenTelemetry SDK 계측 (메트릭, 트레이스, 로그)
2. OpenTelemetry Collector 설정 (수집 → 라우팅 → 백엔드)
3. Prometheus 메트릭 + Grafana 대시보드
4. Loki 로그 집계 + Grafana 통합
5. Tempo 분산 트레이싱
6. SLI/SLO 정의 + Alertmanager 알림

## 2026 Observability 골드 스탠다드

```
[Go Services] → OTel SDK
        ↓
[OTel Collector] ──→ Prometheus (Metrics)
        │          ──→ Loki (Logs)
        │          ──→ Tempo (Traces)
        ↓
[Grafana] ← 통합 대시보드 (Metrics + Logs + Traces 상관분석)
        ↓
[Alertmanager] → Slack / PagerDuty
```

## 핵심 메트릭 (RED Method)

| 메트릭 | 설명 | 예시 |
|--------|------|------|
| **R**ate | 요청 속도 | `http_requests_total` |
| **E**rrors | 에러율 | `http_requests_total{status=~"5.."}` |
| **D**uration | 지연시간 | `http_request_duration_seconds` (p95/p99) |

## SLI/SLO 예시

| SLI | SLO | 에러 버짓 (30일) |
|-----|-----|-----------------|
| 가용성 (성공 요청 비율) | 99.9% | 43.2분 다운타임 |
| 지연시간 (p99 < 500ms) | 99.5% | 0.5% 요청 초과 허용 |

## 참고 자료
- [OpenTelemetry Go SDK](https://opentelemetry.io/docs/languages/go/)
- [Grafana LGTM Stack](https://grafana.com/oss/)
- [SLI/SLO Handbook](https://sre.google/sre-book/service-level-objectives/)
