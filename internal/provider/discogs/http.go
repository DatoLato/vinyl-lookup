package discogs

import (
	"context"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

type httpDoer interface {
	Do(*http.Request) (*http.Response, error)
}

// getWithRetry выполняет GET с повторами на 429 и 5xx.
// build вызывается заново на каждую попытку (req одноразовый).
func getWithRetry(ctx context.Context, hc httpDoer, build func() (*http.Request, error), maxRetries int) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		req, err := build()
		if err != nil {
			return nil, err
		}
		req = req.WithContext(ctx)

		resp, err := hc.Do(req)
		if err == nil && resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode < 500 {
			return resp, nil
		}

		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if attempt >= maxRetries {
				if resp.StatusCode == http.StatusTooManyRequests {
					return nil, ErrRateLimited
				}
				return nil, ErrUnavailable
			}
			if d := parseRetryAfter(resp.Header.Get("Retry-After")); d > 0 {
				if err := sleepCtx(ctx, d); err != nil {
					return nil, err
				}
			} else if err := sleepCtx(ctx, backoff(attempt)); err != nil {
				return nil, err
			}
			continue
		}

		if attempt >= maxRetries {
			return nil, err
		}
		if err := sleepCtx(ctx, backoff(attempt)); err != nil {
			return nil, err
		}
	}
}

func parseRetryAfter(h string) time.Duration {
	if h == "" {
		return 0
	}
	if secs, err := strconv.Atoi(h); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	return 0
}

func backoff(attempt int) time.Duration {
	base := time.Duration(1<<attempt) * 250 * time.Millisecond
	return base + time.Duration(rand.Int63n(int64(base/2)+1))
}
