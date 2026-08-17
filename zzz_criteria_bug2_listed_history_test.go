package retryer_test

import (
	"context"
	"sync"
	"testing"

	"github.com/Bz-Lxt/retryer"
)

func TestHistoryListingsStayIndependent(t *testing.T) {
	r, err := retryer.New(1, 0)
	if err != nil {
		t.Fatal(err)
	}
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := r.Do(context.Background(), func() error { return nil }); err != nil {
				t.Error(err)
			}
		}()
	}
	close(start)
	wg.Wait()
	first := r.History()
	second := r.History()
	if len(first) < 1 || len(second) < 1 {
		t.Fatalf("empty listings first=%d second=%d", len(first), len(second))
	}
	if len(first) != n {
		t.Fatalf("History len=%d want %d", len(first), n)
	}
	first[0] = -1
	if second[0] == -1 {
		t.Fatalf("caller edit leaked into the other listing: %v", second)
	}
}
