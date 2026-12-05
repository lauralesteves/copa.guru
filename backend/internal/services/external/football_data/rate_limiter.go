package football_data

import (
	"context"
	"sync"
	"time"
)

// Free tier of football-data.org allows 10 requests per minute.
const (
	DefaultRateLimit  = 10
	DefaultRateWindow = time.Minute
)

// RateLimiter blocks until a request may be sent, or until ctx is done.
type RateLimiter interface {
	Wait(ctx context.Context) error
}

// Clock abstracts time so the limiter can be tested without real sleeps.
type Clock interface {
	Now() time.Time
	Sleep(ctx context.Context, d time.Duration) error
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

func (realClock) Sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// slidingWindowLimiter allows at most limit calls to Wait in any window.
type slidingWindowLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	clock  Clock
	sent   []time.Time
}

// NewRateLimiter returns a sliding window limiter allowing limit requests per
// window. A nil clock uses the real time.
func NewRateLimiter(limit int, window time.Duration, clock Clock) RateLimiter {
	if clock == nil {
		clock = realClock{}
	}
	return &slidingWindowLimiter{limit: limit, window: window, clock: clock}
}

func (l *slidingWindowLimiter) Wait(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		wait := l.reserve()
		if wait <= 0 {
			return nil
		}
		if err := l.clock.Sleep(ctx, wait); err != nil {
			return err
		}
	}
}

// reserve records a request and returns 0 when there is room in the window,
// or how long to wait before trying again.
func (l *slidingWindowLimiter) reserve() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.clock.Now()
	cutoff := now.Add(-l.window)
	kept := l.sent[:0]
	for _, t := range l.sent {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	l.sent = kept

	if len(l.sent) < l.limit {
		l.sent = append(l.sent, now)
		return 0
	}
	return l.sent[0].Add(l.window).Sub(now)
}
