package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/Bz-Lxt/retryer"
)

func main() {
	r, err := retryer.New(3, 10*time.Millisecond)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	n := 0
	err = r.Do(context.Background(), func() error {
		n++
		if n < 3 {
			return errors.New("not yet")
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("ok attempts=%d\n", r.Attempts())
}
