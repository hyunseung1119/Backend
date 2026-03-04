# ── Stage 1: Build ──
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

# 의존성 먼저 복사 → Docker 캐시 레이어 활용
COPY go.mod go.sum ./
RUN go mod download

# 소스 복사 + 빌드
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server

# ── Stage 2: Run ──
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

# 보안: non-root 사용자로 실행
RUN addgroup -S app && adduser -S app -G app
USER app

WORKDIR /app
COPY --from=builder /server .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

# 헬스체크
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://localhost:8080/health || exit 1

ENTRYPOINT ["./server"]
