package retry

import (
	"context"
	"fmt"
	"math"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
)

type Config struct {
	MaxAttempts int
	InitialWait time.Duration
	MaxWait     time.Duration
	Multiplier  float64
}

// DefaultConfig returns sensible retry defaults
func DefaultConfig() Config {
	return Config{
		MaxAttempts: 3,
		InitialWait: 100 * time.Millisecond,
		MaxWait:     5 * time.Second,
		Multiplier:  2.0,
	}
}

// Do executes fn with retries according to the config. It stops retrying when
// fn returns nil, context is cancelled, or max attempts is reached.
func Do(ctx context.Context, cfg Config, fn func() error) error {
	var lastErr error

	for attempt := 0; attempt < cfg.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := fn(); err != nil {
			lastErr = err

			// don't wait after last attempt
			if attempt < cfg.MaxAttempts-1 {
				wait := cfg.waitDuration(attempt)
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(wait):
				}
			}
			continue
		}

		return nil // success
	}

	return errors.Wrap(lastErr, fmt.Sprintf("after %d attempts", cfg.MaxAttempts))
}

func (c Config) waitDuration(attempt int) time.Duration {
	wait := float64(c.InitialWait) * math.Pow(c.Multiplier, float64(attempt))
	if wait > float64(c.MaxWait) {
		wait = float64(c.MaxWait)
	}
	return time.Duration(wait)
}
