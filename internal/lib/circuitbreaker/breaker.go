package circuitbreaker

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrOpen = errors.New("circuit breaker is open")

type State string

const (
	StateClosed   State = "closed"
	StateOpen     State = "open"
	StateHalfOpen State = "half_open"
)

type Breaker struct {
	mu               sync.Mutex
	state            State
	failures         int
	failureThreshold int
	openUntil        time.Time
	openTimeout      time.Duration
}

func New(
	failureThreshold int,
	openTimeout time.Duration,
) *Breaker {
	if failureThreshold <= 0 {
		failureThreshold = 1
	}
	if openTimeout <= 0 {
		openTimeout = time.Second
	}

	return &Breaker{
		state:            StateClosed,
		failureThreshold: failureThreshold,
		openTimeout:      openTimeout,
	}
}

func (b *Breaker) Execute(
	ctx context.Context,
	fn func(ctx context.Context) error,
) error {
	if err := b.beforeRequest(); err != nil {
		return err
	}

	err := fn(ctx)
	b.afterRequest(err)

	return err
}

func (b *Breaker) beforeRequest() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	if b.state == StateOpen {
		if now.Before(b.openUntil) {
			return ErrOpen
		}

		b.state = StateHalfOpen
	}

	return nil
}

func (b *Breaker) afterRequest(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if err == nil {
		b.state = StateClosed
		b.failures = 0
		b.openUntil = time.Time{}
		return
	}

	b.failures++
	if b.failures >= b.failureThreshold {
		b.state = StateOpen
		b.openUntil = time.Now().Add(b.openTimeout)
	}
}
