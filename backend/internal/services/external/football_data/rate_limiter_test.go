package football_data

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// fakeClock advances its time on Sleep instead of blocking.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	sleeps []time.Duration
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sleeps = append(c.sleeps, d)
	c.now = c.now.Add(d)
	return nil
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func TestRateLimiter_AllowsUpToLimitWithoutWaiting(t *testing.T) {
	clock := newFakeClock()
	limiter := NewRateLimiter(DefaultRateLimit, DefaultRateWindow, clock)

	for i := 0; i < DefaultRateLimit; i++ {
		if err := limiter.Wait(context.Background()); err != nil {
			t.Fatalf("Wait #%d: unexpected error: %v", i, err)
		}
	}
	if len(clock.sleeps) != 0 {
		t.Errorf("sleeps = %v, want none", clock.sleeps)
	}
}

func TestRateLimiter_WaitsForOldestRequestToLeaveWindow(t *testing.T) {
	clock := newFakeClock()
	limiter := NewRateLimiter(10, time.Minute, clock)

	for i := 0; i < 10; i++ {
		if err := limiter.Wait(context.Background()); err != nil {
			t.Fatal(err)
		}
		clock.Advance(2 * time.Second)
	}
	// 20s have passed since the first request: the 11th must wait 40s.
	if err := limiter.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(clock.sleeps) != 1 || clock.sleeps[0] != 40*time.Second {
		t.Errorf("sleeps = %v, want [40s]", clock.sleeps)
	}
}

func TestRateLimiter_SlotsFreeAfterWindow(t *testing.T) {
	clock := newFakeClock()
	limiter := NewRateLimiter(2, time.Minute, clock)

	_ = limiter.Wait(context.Background())
	_ = limiter.Wait(context.Background())
	clock.Advance(time.Minute)

	if err := limiter.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(clock.sleeps) != 0 {
		t.Errorf("sleeps = %v, want none", clock.sleeps)
	}
}

func TestRateLimiter_CancelledContext(t *testing.T) {
	clock := newFakeClock()
	limiter := NewRateLimiter(1, time.Minute, clock)
	_ = limiter.Wait(context.Background())

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := limiter.Wait(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

func TestRateLimiter_ConcurrentCallsRespectLimit(t *testing.T) {
	clock := newFakeClock()
	limiter := NewRateLimiter(3, time.Minute, clock)

	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = limiter.Wait(context.Background())
		}()
	}
	wg.Wait()

	if len(clock.sleeps) != 0 {
		t.Errorf("sleeps = %v, want none", clock.sleeps)
	}
	_ = limiter.Wait(context.Background())
	if len(clock.sleeps) != 1 || clock.sleeps[0] != time.Minute {
		t.Errorf("sleeps = %v, want [1m]", clock.sleeps)
	}
}

func TestRealClock_SleepHonoursContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := (realClock{}).Sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}
