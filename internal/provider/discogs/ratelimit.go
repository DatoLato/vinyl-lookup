package discogs

import (
	"context"
	"sync"
	"time"
)

// Limiter выдерживает минимальный интервал между последовательными
// вызовами Wait. Достаточно строгий для лимита Discogs (60 req/min).
type Limiter struct {
	mu       sync.Mutex
	interval time.Duration
	last     time.Time
}

// NewLimiter создаёт лимитер с фиксированным интервалом.
func NewLimiter(interval time.Duration) *Limiter {
	return &Limiter{interval: interval}
}

// Wait блокируется до момента, когда следующий запрос разрешён.
// Уважает отмену контекста.
func (l *Limiter) Wait(ctx context.Context) error {
	l.mu.Lock()
	now := time.Now()
	next := l.last.Add(l.interval)
	if next.After(now) {
		l.last = next
		l.mu.Unlock()
		return sleepCtx(ctx, next.Sub(now))
	}
	l.last = now
	l.mu.Unlock()
	return nil
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
