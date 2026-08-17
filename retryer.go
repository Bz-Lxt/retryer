package retryer

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrInvalidConfig is returned when max < 1 or backoff < 0.
var ErrInvalidConfig = errors.New("retryer: invalid config")

// Runner retries a function with a fixed backoff.
type Runner struct {
	mu       sync.Mutex
	max      int
	backoff  time.Duration
	attempts int
	history  []int
}

// New creates a Runner. max is the inclusive attempt budget.
func New(max int, backoff time.Duration) (*Runner, error) {
	if max < 1 || backoff < 0 {
		return nil, ErrInvalidConfig
	}
	return &Runner{
		max:     max,
		backoff: backoff,
	}, nil
}

// Do calls fn up to max times until it returns nil or ctx is done.
func (r *Runner) Do(ctx context.Context, fn func() error) error {
	if err := ctx.Err(); err != nil {
		r.setAttempts(0)
		return err
	}
	var last error
	n := 0
	for i := 0; i < r.max; i++ {
		if err := ctx.Err(); err != nil {
			r.setAttempts(n)
			return err
		}
		last = fn()
		n++
		if last == nil {
			r.setAttempts(n)
			return nil
		}
		if i == r.max-1 {
			break
		}
		timer := time.NewTimer(r.backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			r.setAttempts(n)
			return ctx.Err()
		case <-timer.C:
		}
	}
	r.setAttempts(n)
	return last
}

// Attempts returns how many times the latest Do called fn.
func (r *Runner) Attempts() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.attempts
}

// History returns a snapshot of the attempt counts recorded for each Do call.
// The returned slice is a copy; mutating it does not affect the Runner, and
// two snapshots do not alias each other.
func (r *Runner) History() []int {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]int, len(r.history))
	copy(out, r.history)
	return out
}

func (r *Runner) setAttempts(n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.attempts = n
	r.history = append(r.history, n)
}
