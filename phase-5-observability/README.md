# Phase 5: Observability

> OpenTelemetry + Prometheus/Grafana (또는 CloudWatch) + Sentry

## 학습 목표

1. Go 서비스에 OpenTelemetry SDK 계측 (메트릭, 트레이스, 로그)
2. OpenTelemetry Collector 설정 (수집 → 라우팅 → 백엔드)
3. **Option A**: Prometheus 메트릭 + Grafana 대시보드 (자체 서버)
4. **Option B**: CloudWatch Metrics + Dashboard (AWS 중심)
5. Sentry 에러 추적 (옵션)
6. SLI/SLO 정의 + 핵심 지표 대시보드

## Observability 아키텍처

### Option A: Prometheus + Grafana (오픈소스)

```
[Go Services] → OTel SDK
        ↓
[OTel Collector] ──→ Prometheus (Metrics)
        │          ──→ Grafana (Dashboard)
        ↓
[Sentry] ← 에러 추적
        ↓
[Alertmanager] → Slack / PagerDuty
```

### Option B: AWS CloudWatch (관리형)

```
[Go Services] → OTel SDK
        ↓
[OTel Collector] ──→ CloudWatch Metrics
        │          ──→ CloudWatch Logs
        │          ──→ CloudWatch Dashboard
        ↓
[Sentry] ← 에러 추적
        ↓
[CloudWatch Alarms] → SNS → Slack / Email
```

### 어떤 걸 선택할까?

| 기준 | Prometheus + Grafana | CloudWatch |
|------|---------------------|------------|
| 비용 | 서버 비용 (EC2/EKS) | 메트릭/로그 양 비례 과금 |
| 운영 난이도 | 직접 운영 필요 | AWS 관리형 |
| 커스터마이징 | 무한대 | 제한적 |
| 학습 가치 | 업계 표준 경험 | AWS 생태계 이해 |
| 포폴 임팩트 | 높음 (직접 구축) | 중간 (AWS 활용) |
| **추천** | **메인으로 구축** | **AWS 배포 시 병행** |

> 둘 다 경험하는 것이 최고. 로컬/dev는 Prometheus+Grafana, AWS 배포 시 CloudWatch도 연동.

## 핵심 지표 (반드시 수집)

### 트래픽 "증명"용 필수 지표

| 지표 | 설명 | 수집 방법 |
|------|------|----------|
| **p95 / p99 latency** | 요청 지연시간 분포 | OTel histogram → Prometheus/CloudWatch |
| **RPS (Requests Per Second)** | 초당 요청 수 | `rate(http_requests_total[1m])` |
| **Error rate** | 에러 비율 (5xx / total) | `rate(http_errors_total[1m]) / rate(http_requests_total[1m])` |
| **CPU / Memory** | 서비스 리소스 사용량 | cAdvisor / CloudWatch Container Insights |
| **DB connections** | 활성 DB 커넥션 수 | `pg_stat_activity` / 커넥션 풀 메트릭 |
| **Cache hit rate** | Redis 캐시 적중률 | `keyspace_hits / (keyspace_hits + keyspace_misses)` |

### RED Method (서비스별)

| 메트릭 | 설명 | 예시 |
|--------|------|------|
| **R**ate | 요청 속도 | `http_requests_total` |
| **E**rrors | 에러율 | `http_requests_total{status=~"5.."}` |
| **D**uration | 지연시간 | `http_request_duration_seconds` (p95/p99) |

### USE Method (인프라)

| 메트릭 | 설명 | 예시 |
|--------|------|------|
| **U**tilization | 자원 사용률 | CPU %, Memory % |
| **S**aturation | 자원 포화도 | 큐 길이, 대기 중 고루틴 수 |
| **E**rrors | 자원 에러 | 디스크 에러, 네트워크 드랍 |

## SLI/SLO

| SLI | SLO | 에러 버짓 (30일) |
|-----|-----|-----------------|
| 가용성 (성공 요청 비율) | 99.9% | 43.2분 다운타임 |
| 지연시간 (p99 < 500ms) | 99.5% | 0.5% 요청 초과 허용 |
| 에러율 (5xx < 0.1%) | 99.9% | 월 ~4300건 에러 허용 (430만 요청 기준) |

## Grafana 대시보드 구성 (예정)

```
Dashboard: E-Commerce Platform Overview
├── Row 1: Traffic
│   ├── RPS (전체 + 서비스별)
│   ├── Error rate (%)
│   └── p95 / p99 latency
├── Row 2: Infrastructure
│   ├── CPU / Memory per pod
│   ├── DB connections (active / idle / waiting)
│   └── Redis memory + cache hit rate
├── Row 3: Business
│   ├── 주문 생성 수 / 분
│   ├── 결제 성공 / 실패 비율
│   └── 알림 발송 수
└── Row 4: Alerts
    ├── SLO burn rate
    └── 에러 버짓 잔여량
```

## 디렉터리 구조

```
phase-5-observability/
├── otel-collector/         # OTel Collector 설정
│   └── otel-config.yaml
├── prometheus/             # Prometheus 설정
│   ├── prometheus.yml      # 스크레이프 설정
│   └── alerts/             # 알림 규칙
├── grafana/                # Grafana 대시보드
│   ├── dashboards/         # JSON 대시보드
│   └── provisioning/       # 자동 프로비저닝
├── cloudwatch/             # CloudWatch 설정 (AWS 배포 시)
│   ├── dashboard.json      # CloudWatch Dashboard 정의
│   └── alarms.tf           # Terraform으로 알림 설정
├── sentry/                 # Sentry 설정 (옵션)
└── loki/                   # 로그 집계 (Grafana 스택 선택 시)
```

## 참고 자료
- [OpenTelemetry Go SDK](https://opentelemetry.io/docs/languages/go/)
- [Grafana LGTM Stack](https://grafana.com/oss/)
- [SLI/SLO Handbook](https://sre.google/sre-book/service-level-objectives/)
- [CloudWatch Container Insights](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/ContainerInsights.html)
- [Sentry Go SDK](https://docs.sentry.io/platforms/go/)
