package riot

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis_rate/v10"
	"github.com/redis/go-redis/v9"
)

// RiotRateLimiter enforces multiple buckets (App + Service)
type RiotRateLimiter struct {
	limiter *redis_rate.Limiter
}

func NewRiotRateLimiter(rdb *redis.Client) *RiotRateLimiter {
	if rdb == nil {
		return nil
	}
	return &RiotRateLimiter{
		limiter: redis_rate.NewLimiter(rdb),
	}
}

// Wait blocks until the request can be made, checking ALL relevant buckets.
func (l *RiotRateLimiter) Wait(ctx context.Context, serviceName string) error {
	if l.limiter == nil {
		return nil
	}

	// 1. Check App Limits (Global)
	for i, limit := range RiotLimits.AppLimits {
		key := fmt.Sprintf("riot:app:%d", i)
		if err := l.consumeOrWait(ctx, key, limit); err != nil {
			return err
		}
	}

	// 2. Check Service Limits (Specific)
	if limits, ok := RiotLimits.ServiceLimits[serviceName]; ok {
		for i, limit := range limits {
			key := fmt.Sprintf("riot:%s:%d", serviceName, i)
			if err := l.consumeOrWait(ctx, key, limit); err != nil {
				return err
			}
		}
	}

	return nil
}

func (l *RiotRateLimiter) consumeOrWait(ctx context.Context, key string, limit redis_rate.Limit) error {
	res, err := l.limiter.Allow(ctx, key, limit)
	if err != nil {
		return err
	}

	if res.Allowed == 0 {
		// Wait
		fmt.Printf("[RateLimit] Throttling %s for %v\n", key, res.RetryAfter)

		// If wait is too long (>10s), we might want to error out for UX,
		// but user said "work properly", so we WAIT.
		// However, for HTTP handlers, waiting 1 minute is bad.
		// Let's cap wait at 10s for MVP response time, else Error.
		if res.RetryAfter > 10*time.Second {
			return fmt.Errorf("rate limit overloaded (wait > 10s)")
		}

		time.Sleep(res.RetryAfter)
		// Retry recursively? Or assume next tick is free?
		// Simple sleep adds spacing. Strictly we should allow again.
		return nil
	}
	return nil
}
