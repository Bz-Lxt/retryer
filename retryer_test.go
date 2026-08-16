package retryer

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errFail = errors.New("fail")

func TestSucceedsOnThird(t *testing.T) {
	r, err := New(3, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	err = r.Do(context.Background(), func() error {
		n++
		if n < 3 {
			return errFail
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if r.Attempts() != 3 {
		t.Fatalf("Attempts=%d want 3", r.Attempts())
	}
}

func TestCanceledSkipsFn(t *testing.T) {
	r, err := New(3, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := 0
	err = r.Do(ctx, func() error {
		called++
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	if called != 0 {
		t.Fatalf("fn called %d times", called)
	}
}

func TestNewInvalidConfig(t *testing.T) {
	_, err := New(0, time.Millisecond)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("want ErrInvalidConfig, got %v", err)
	}
}

func TestLastErrorPreserved(t *testing.T) {
	r, err := New(2, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = r.Do(context.Background(), func() error {
		return errFail
	})
	if !errors.Is(err, errFail) {
		t.Fatalf("want errFail, got %v", err)
	}
	if r.Attempts() != 2 {
		t.Fatalf("Attempts=%d want 2", r.Attempts())
	}
}
