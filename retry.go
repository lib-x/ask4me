package ask4me

import (
	"context"
	"math"
	"time"
)

// coalesceBackoff returns def when d is zero.
func coalesceBackoff(d, def time.Duration) time.Duration {
	if d == 0 {
		return def
	}
	return d
}

// nextBackoff applies exponential back-off (factor 1.6) capped at max.
func nextBackoff(current, max time.Duration) time.Duration {
	next := time.Duration(math.Floor(float64(current) * 1.6))
	if next > max {
		return max
	}
	return next
}

// sleepCtx sleeps for d or returns early when ctx is cancelled.
func sleepCtx(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
