package distributedlock

// Redis 분산락 구현
//
// 학습 포인트:
// 1. SET NX EX: 원자적 락 획득 (key가 없을 때만 set + TTL)
// 2. 락 소유자 검증: 다른 사람의 락을 해제하면 안 됨
// 3. Lua 스크립트: 비교 + 삭제를 원자적으로
// 4. Redlock 한계: Martin Kleppmann의 비판 — clock drift, GC pause
// 5. 최종 방어선: DB의 UNIQUE constraint

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// DistributedLock represents a lock on a shared resource.
type DistributedLock struct {
	client *redis.Client
	key    string
	value  string        // lock owner identifier
	ttl    time.Duration // lock expiry
}

// NewLock creates a new distributed lock.
// key: 잠글 리소스 (e.g., "lock:seat:seat-uuid")
// ttl: 락 만료 시간 (e.g., 10분 — 결제 제한 시간)
func NewLock(client *redis.Client, key string, ttl time.Duration) *DistributedLock {
	return &DistributedLock{
		client: client,
		key:    key,
		value:  uuid.New().String(), // 고유 owner ID
		ttl:    ttl,
	}
}

// Acquire tries to obtain the lock.
// Returns true if lock was acquired, false if already held.
//
// Redis 명령: SET key value NX EX seconds
// NX = "Not eXists" — key가 없을 때만 set
// EX = TTL in seconds
func (l *DistributedLock) Acquire(ctx context.Context) (bool, error) {
	result, err := l.client.SetNX(ctx, l.key, l.value, l.ttl).Result()
	if err != nil {
		return false, fmt.Errorf("acquire lock: %w", err)
	}
	return result, nil
}

// Release releases the lock, but ONLY if we own it.
//
// 왜 Lua 스크립트인가?
// - GET + DEL을 두 명령으로 하면 race condition 발생
// - Lua 스크립트는 Redis에서 원자적으로 실행
//
// 위험한 안티패턴: DEL key (소유자 확인 없이 삭제)
// → 다른 프로세스의 락을 날릴 수 있음!
var releaseLuaScript = redis.NewScript(`
	if redis.call("GET", KEYS[1]) == ARGV[1] then
		return redis.call("DEL", KEYS[1])
	else
		return 0
	end
`)

func (l *DistributedLock) Release(ctx context.Context) (bool, error) {
	result, err := releaseLuaScript.Run(ctx, l.client, []string{l.key}, l.value).Int64()
	if err != nil {
		return false, fmt.Errorf("release lock: %w", err)
	}
	return result == 1, nil
}

// Extend extends the lock TTL (for long-running operations).
// ONLY if we still own the lock.
var extendLuaScript = redis.NewScript(`
	if redis.call("GET", KEYS[1]) == ARGV[1] then
		return redis.call("PEXPIRE", KEYS[1], ARGV[2])
	else
		return 0
	end
`)

func (l *DistributedLock) Extend(ctx context.Context, duration time.Duration) (bool, error) {
	result, err := extendLuaScript.Run(
		ctx, l.client,
		[]string{l.key},
		l.value,
		duration.Milliseconds(),
	).Int64()
	if err != nil {
		return false, fmt.Errorf("extend lock: %w", err)
	}
	return result == 1, nil
}

// ── 사용 예시 (좌석 선점) ──
//
//   lock := NewLock(redisClient, "lock:seat:"+seatID, 10*time.Minute)
//
//   acquired, err := lock.Acquire(ctx)
//   if err != nil {
//       return fmt.Errorf("lock error: %w", err)
//   }
//   if !acquired {
//       return errors.New("seat already held by another user")
//   }
//
//   // 좌석 선점 성공! DB에도 상태 업데이트
//   // ... (결제 대기)
//
//   // 결제 완료 후 락 해제
//   released, err := lock.Release(ctx)
//
//
// ── Redlock은 왜 안 쓰나? ──
//
// Martin Kleppmann의 비판 (2016):
// 1. Clock drift: 서버 시계가 어긋나면 동시에 2명이 락 보유 가능
// 2. GC pause: 락 획득 후 GC가 길게 걸리면 TTL 만료 → 다른 프로세스가 획득
// 3. Network delay: 락 획득 메시지가 지연되면 이미 만료된 락으로 작업
//
// 우리의 접근:
// - 단일 Redis로 충분 (ElastiCache Multi-AZ가 가용성 보장)
// - 최종 정합성은 PostgreSQL의 UNIQUE constraint로 보장
// - "완벽한 분산락은 없다" → 이를 인지하고 방어적 설계
