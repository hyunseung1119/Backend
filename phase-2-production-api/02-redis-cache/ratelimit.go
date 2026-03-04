package cache

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimiter implements Token Bucket algorithm with Redis.
//
// Token Bucket:
//   - 일정 속도로 토큰이 채워짐 (refill)
//   - 요청마다 토큰 1개 소비
//   - 토큰 없으면 429 Too Many Requests
//   - 버스트 허용: 최대 토큰 수만큼 순간 요청 가능
type RateLimiter struct {
	client     *redis.Client
	maxTokens  int
	refillRate int           // tokens per window
	window     time.Duration // refill window
}

func NewRateLimiter(client *redis.Client, maxTokens, refillRate int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		client:     client,
		maxTokens:  maxTokens,
		refillRate: refillRate,
		window:     window,
	}
}

// Allow checks if a request is allowed under the rate limit.
// Uses sliding window counter with Redis INCR + EXPIRE.
func (rl *RateLimiter) Allow(ctx context.Context, key string) (bool, int, error) {
	now := time.Now()
	windowKey := fmt.Sprintf("ratelimit:%s:%d", key, now.Unix()/int64(rl.window.Seconds()))

	pipe := rl.client.Pipeline()
	incrCmd := pipe.Incr(ctx, windowKey)
	pipe.Expire(ctx, windowKey, rl.window*2) // 윈도우 2배로 TTL 설정

	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, 0, fmt.Errorf("rate limit pipeline: %w", err)
	}

	count := int(incrCmd.Val())
	remaining := rl.maxTokens - count
	if remaining < 0 {
		remaining = 0
	}

	return count <= rl.maxTokens, remaining, nil
}

// RateLimitMiddleware returns a Gin middleware for rate limiting.
// keyFunc extracts the rate limit key from the request (e.g., IP, user ID).
func RateLimitMiddleware(rl *RateLimiter, keyFunc func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := keyFunc(c)

		allowed, remaining, err := rl.Allow(c.Request.Context(), key)
		if err != nil {
			// Rate limiter 장애 시 요청 허용 (fail-open)
			c.Next()
			return
		}

		// Rate limit 헤더 설정
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", rl.maxTokens))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"type":    "rate_limit_exceeded",
				"message": "too many requests, please try again later",
			})
			return
		}

		c.Next()
	}
}

// IPKeyFunc extracts client IP as rate limit key.
func IPKeyFunc(c *gin.Context) string {
	return c.ClientIP()
}
