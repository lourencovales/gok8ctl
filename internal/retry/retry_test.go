package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.MaxAttempts != 3 {
		t.Errorf("MaxAttempts = %d; want 3", cfg.MaxAttempts)
	}
	if cfg.InitialWait != 100*time.Millisecond {
		t.Errorf("InitialWait = %v; want 100ms", cfg.InitialWait)
	}
	if cfg.MaxWait != 5*time.Second {
		t.Errorf("MaxWait = %v; want 5s", cfg.MaxWait)
	}
	if cfg.Multiplier != 2.0 {
		t.Errorf("Multiplier = %v; want 2.0", cfg.Multiplier)
	}
}

func TestDo_Success(t *testing.T) {
	cfg := Config{MaxAttempts: 3, InitialWait: time.Millisecond, MaxWait: time.Second, Multiplier: 2}

	calls := 0
	err := Do(context.Background(), cfg, func() error {
		calls++
		return nil
	})

	if err != nil {
		t.Errorf("Do() = %v; want nil", err)
	}
	if calls != 1 {
		t.Errorf("calls = %d; want 1", calls)
	}
}

func TestDo_EventualSuccess(t *testing.T) {
	cfg := Config{MaxAttempts: 3, InitialWait: time.Millisecond, MaxWait: time.Second, Multiplier: 2}

	calls := 0
	err := Do(context.Background(), cfg, func() error {
		calls++
		if calls < 3 {
			return errors.New("not yet")
		}
		return nil
	})

	if err != nil {
		t.Errorf("Do() = %v; want nil", err)
	}
	if calls != 3 {
		t.Errorf("calls = %d; want 3", calls)
	}
}

func TestDo_MaxAttempts(t *testing.T) {
	cfg := Config{MaxAttempts: 3, InitialWait: time.Millisecond, MaxWait: time.Second, Multiplier: 2}

	calls := 0
	testErr := errors.New("always fails")
	err := Do(context.Background(), cfg, func() error {
		calls++
		return testErr
	})

	if err == nil {
		t.Error("Do() = nil; want error")
	}
	if calls != 3 {
		t.Errorf("calls = %d; want 3", calls)
	}
}

func TestDo_ContextCanceled(t *testing.T) {
	cfg := Config{MaxAttempts: 10, InitialWait: time.Second, MaxWait: time.Second, Multiplier: 2}

	ctx, cancel := context.WithCancel(context.Background())

	calls := 0
	go func() {
		time.Sleep(5 * time.Millisecond)
		cancel()
	}()

	err := Do(ctx, cfg, func() error {
		calls++
		return errors.New("fail")
	})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Do() = %v; want context.Canceled", err)
	}
}

func TestDo_ContextAlreadyCanceled(t *testing.T) {
	cfg := Config{MaxAttempts: 3, InitialWait: time.Millisecond, MaxWait: time.Second, Multiplier: 2}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	calls := 0
	err := Do(ctx, cfg, func() error {
		calls++
		return nil
	})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Do() = %v; want context.Canceled", err)
	}
	if calls != 0 {
		t.Errorf("calls = %d; want 0", calls)
	}
}

func TestConfig_WaitDuration(t *testing.T) {
	cfg := Config{InitialWait: 100 * time.Millisecond, MaxWait: time.Second, Multiplier: 2}

	tests := []struct {
		attempt int
		want    time.Duration
	}{
		{0, 100 * time.Millisecond},
		{1, 200 * time.Millisecond},
		{2, 400 * time.Millisecond},
		{3, 800 * time.Millisecond},
		{4, time.Second}, // capped at MaxWait
		{5, time.Second},
	}

	for _, tt := range tests {
		got := cfg.waitDuration(tt.attempt)
		if got != tt.want {
			t.Errorf("waitDuration(%d) = %v; want %v", tt.attempt, got, tt.want)
		}
	}
}
