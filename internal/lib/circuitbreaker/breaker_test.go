package circuitbreaker

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestExecuteSuccessKeepsClosed(t *testing.T) {
	breaker := New(2, time.Minute)

	err := breaker.Execute(context.Background(), func(ctx context.Context) error {
		return nil
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	if breaker.state != StateClosed {
		t.Fatalf("expected state %s, got %s", StateClosed, breaker.state)
	}
	if breaker.failures != 0 {
		t.Fatalf("expected failures 0, got %d", breaker.failures)
	}
}

func TestExecuteOpensAfterThreshold(t *testing.T) {
	breaker := New(2, time.Minute)
	expectedErr := errors.New("external service failed")

	for i := 0; i < 2; i++ {
		err := breaker.Execute(context.Background(), func(ctx context.Context) error {
			return expectedErr
		})
		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected external error, got %v", err)
		}
	}

	if breaker.state != StateOpen {
		t.Fatalf("expected state %s, got %s", StateOpen, breaker.state)
	}

	err := breaker.Execute(context.Background(), func(ctx context.Context) error {
		t.Fatal("function must not be called while breaker is open")
		return nil
	})
	if !errors.Is(err, ErrOpen) {
		t.Fatalf("expected ErrOpen, got %v", err)
	}
}

func TestExecuteHalfOpenClosesAfterSuccess(t *testing.T) {
	breaker := New(1, time.Millisecond)

	_ = breaker.Execute(context.Background(), func(ctx context.Context) error {
		return errors.New("external service failed")
	})
	if breaker.state != StateOpen {
		t.Fatalf("expected state %s, got %s", StateOpen, breaker.state)
	}

	time.Sleep(2 * time.Millisecond)

	err := breaker.Execute(context.Background(), func(ctx context.Context) error {
		if breaker.state != StateHalfOpen {
			t.Fatalf("expected state %s during probe, got %s", StateHalfOpen, breaker.state)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	if breaker.state != StateClosed {
		t.Fatalf("expected state %s, got %s", StateClosed, breaker.state)
	}
	if breaker.failures != 0 {
		t.Fatalf("expected failures 0, got %d", breaker.failures)
	}
}

func TestExecuteHalfOpenReopensAfterFailure(t *testing.T) {
	breaker := New(1, time.Millisecond)

	_ = breaker.Execute(context.Background(), func(ctx context.Context) error {
		return errors.New("external service failed")
	})
	time.Sleep(2 * time.Millisecond)

	err := breaker.Execute(context.Background(), func(ctx context.Context) error {
		return errors.New("external service still failed")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if breaker.state != StateOpen {
		t.Fatalf("expected state %s, got %s", StateOpen, breaker.state)
	}
}

func TestNewNormalizesInvalidConfig(t *testing.T) {
	breaker := New(0, 0)

	if breaker.failureThreshold != 1 {
		t.Fatalf("expected threshold 1, got %d", breaker.failureThreshold)
	}
	if breaker.openTimeout != time.Second {
		t.Fatalf("expected timeout %s, got %s", time.Second, breaker.openTimeout)
	}
}
