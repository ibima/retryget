package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// DefaultAttempts is the total number of tries per URL.
	DefaultAttempts = 4
	// DefaultBaseDelay is the wait before the first retry.
	DefaultBaseDelay = 200 * time.Millisecond
	// DefaultMaxDelay caps the exponential growth of the delay.
	DefaultMaxDelay = 2 * time.Second
)

// ErrNoURLs is returned when the input holds no usable URL lines.
var ErrNoURLs = errors.New("no urls to fetch")

// Config controls how many tries a URL gets and how long the client waits
// between them. Zero values are replaced by the package defaults.
type Config struct {
	Attempts  int
	BaseDelay time.Duration
	MaxDelay  time.Duration
	Client    *http.Client
	Sleep     func(time.Duration)
}

// Normalize returns a copy of the config with defaults filled in.
func (c Config) Normalize() Config {
	if c.Attempts < 1 {
		c.Attempts = DefaultAttempts
	}
	if c.BaseDelay <= 0 {
		c.BaseDelay = DefaultBaseDelay
	}
	if c.MaxDelay <= 0 {
		c.MaxDelay = DefaultMaxDelay
	}
	if c.MaxDelay < c.BaseDelay {
		c.MaxDelay = c.BaseDelay
	}
	if c.Client == nil {
		c.Client = &http.Client{Timeout: 10 * time.Second}
	}
	if c.Sleep == nil {
		c.Sleep = time.Sleep
	}
	return c
}

// Outcome records what happened for a single URL.
type Outcome struct {
	URL        string
	Status     int
	Attempts   int
	DurationMS int64
	BodyBytes  int
	Err        string
}

// OK reports whether the URL answered with a 2xx status and no transport error.
func (o Outcome) OK() bool {
	return o.Err == "" && o.Status >= 200 && o.Status < 300
}

// Backoff returns the delay to apply before retry number retry (1-based).
// The delay doubles per retry and never exceeds max.
func Backoff(base, max time.Duration, retry int) time.Duration {
	if retry < 1 {
		retry = 1
	}
	delay := base
	for i := 1; i < retry; i++ {
		delay *= 2
		if delay >= max {
			return max
		}
	}
	if delay > max {
		return max
	}
	return delay
}

// Retryable reports whether a response status is worth another attempt.
func Retryable(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

// Fetch performs a GET against url, retrying retryable failures. The response
// body is drained and discarded so the connection can be reused.
func Fetch(ctx context.Context, url string, cfg Config) Outcome {
	cfg = cfg.Normalize()
	start := time.Now()
	out := Outcome{URL: url}
	var lastErr error
	for attempt := 1; attempt <= cfg.Attempts; attempt++ {
		if attempt > 1 {
			cfg.Sleep(Backoff(cfg.BaseDelay, cfg.MaxDelay, attempt-1))
		}
		out.Attempts = attempt
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			lastErr = err
			break
		}
		resp, err := cfg.Client.Do(req)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				break
			}
			continue
		}
		written, copyErr := io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		out.Status = resp.StatusCode
		out.BodyBytes = int(written)
		if copyErr != nil {
			lastErr = copyErr
		}
		if Retryable(resp.StatusCode) && attempt < cfg.Attempts {
			lastErr = fmt.Errorf("retryable status %d", resp.StatusCode)
			continue
		}
		lastErr = nil
		break
	}
	if out.Status == 0 && lastErr != nil {
		out.Err = lastErr.Error()
	}
	out.DurationMS = time.Since(start).Milliseconds()
	return out
}
