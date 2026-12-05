package diff

import (
	"errors"
	"sync"
	"testing"
)

func TestCompareConcurrentSafe(t *testing.T) {
	const workers = 16
	var wait sync.WaitGroup
	errs := make(chan error, workers)

	wait.Add(workers)
	for index := 0; index < workers; index++ {
		go func() {
			defer wait.Done()
			result, err := Compare("hello\nold\n", "hello\nnew\n", "trim")
			if err != nil {
				errs <- err
				return
			}
			if len(result.Rows) == 0 {
				errs <- errors.New("expected rows from concurrent Compare")
			}
		}()
	}
	wait.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}
