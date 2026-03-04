package circuitbreaker

// 서킷브레이커 패턴 구현
//
// 학습 포인트:
// 1. 연쇄 장애 방지: 하나의 서비스 장애가 전체로 전파되는 것을 차단
// 2. 3가지 상태: Closed → Open → Half-Open
// 3. 재시도 폭탄 방지: exponential backoff + jitter
// 4. 타임아웃 계층: client > gateway > service

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"sync"
	"time"
)

// State represents the circuit breaker state.
type State int

const (
	StateClosed   State = iota // 정상: 요청 통과
	StateOpen                  // 차단: 요청 즉시 실패
	StateHalfOpen              // 시험: 일부 요청만 통과
)

func (s State) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

var ErrCircuitOpen = errors.New("circuit breaker is open")

// CircuitBreaker implements the circuit breaker pattern.
type CircuitBreaker struct {
	mu sync.Mutex

	state           State
	failureCount    int
	successCount    int
	failureThreshold int
	successThreshold int // half-open에서 closed로 돌아가기 위한 연속 성공 수
	timeout         time.Duration  // open 상태 유지 시간
	lastFailureTime time.Time
}

// Config holds circuit breaker configuration.
type Config struct {
	FailureThreshold int           // closed → open 전환 기준 (기본: 5)
	SuccessThreshold int           // half-open → closed 전환 기준 (기본: 3)
	Timeout          time.Duration // open → half-open 전환 대기 (기본: 30초)
}

func New(cfg Config) *CircuitBreaker {
	if cfg.FailureThreshold == 0 {
		cfg.FailureThreshold = 5
	}
	if cfg.SuccessThreshold == 0 {
		cfg.SuccessThreshold = 3
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}

	return &CircuitBreaker{
		state:            StateClosed,
		failureThreshold: cfg.FailureThreshold,
		successThreshold: cfg.SuccessThreshold,
		timeout:          cfg.Timeout,
	}
}

// Execute runs the given function through the circuit breaker.
func (cb *CircuitBreaker) Execute(ctx context.Context, fn func(ctx context.Context) error) error {
	cb.mu.Lock()
	state := cb.currentState()
	cb.mu.Unlock()

	switch state {
	case StateOpen:
		return ErrCircuitOpen

	case StateHalfOpen, StateClosed:
		err := fn(ctx)

		cb.mu.Lock()
		defer cb.mu.Unlock()

		if err != nil {
			cb.onFailure()
			return err
		}

		cb.onSuccess()
		return nil

	default:
		return ErrCircuitOpen
	}
}

func (cb *CircuitBreaker) currentState() State {
	if cb.state == StateOpen {
		// 타임아웃 경과 → half-open으로 전환
		if time.Since(cb.lastFailureTime) > cb.timeout {
			cb.state = StateHalfOpen
			cb.successCount = 0
		}
	}
	return cb.state
}

func (cb *CircuitBreaker) onSuccess() {
	switch cb.state {
	case StateClosed:
		cb.failureCount = 0

	case StateHalfOpen:
		cb.successCount++
		if cb.successCount >= cb.successThreshold {
			cb.state = StateClosed
			cb.failureCount = 0
			cb.successCount = 0
		}
	}
}

func (cb *CircuitBreaker) onFailure() {
	switch cb.state {
	case StateClosed:
		cb.failureCount++
		if cb.failureCount >= cb.failureThreshold {
			cb.state = StateOpen
			cb.lastFailureTime = time.Now()
		}

	case StateHalfOpen:
		cb.state = StateOpen
		cb.lastFailureTime = time.Now()
		cb.successCount = 0
	}
}

// State returns the current circuit breaker state.
func (cb *CircuitBreaker) State() State {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.currentState()
}

// ── Retry with Exponential Backoff + Jitter ──
//
// 재시도 폭탄 방지:
// - 모든 클라이언트가 동시에 재시도하면 서버가 다시 죽음
// - jitter로 재시도 시점을 분산

// RetryWithBackoff retries a function with exponential backoff.
func RetryWithBackoff(ctx context.Context, maxRetries int, baseDuration time.Duration, fn func(ctx context.Context) error) error {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if err := fn(ctx); err != nil {
			lastErr = err

			if attempt == maxRetries {
				break
			}

			// Exponential backoff: base * 2^attempt
			backoff := baseDuration * time.Duration(math.Pow(2, float64(attempt)))

			// Full jitter: random between 0 and backoff
			jitter := time.Duration(rand.Int63n(int64(backoff)))

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(jitter):
				continue
			}
		} else {
			return nil // 성공
		}
	}

	return lastErr
}
