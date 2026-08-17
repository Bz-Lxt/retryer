package retryer_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/retryer"
)

func TestCallsMatchesSuccessfulRuns(t *testing.T) {
	r, err := retryer.New(3, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	const n = 100
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := r.Do(context.Background(), func() error { return nil }); err != nil {
				errs <- err
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("Do: %v", err)
	}
	if r.Calls() != int64(n) {
		t.Fatalf("Calls=%d want %d", r.Calls(), n)
	}
}
