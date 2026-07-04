package unique_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/martin3zra/faker/unique"
)

func TestRetryProducesDistinct(t *testing.T) {
	tr := unique.New(1000)
	seen := map[int]bool{}
	i := 0
	for range 100 {
		v, err := tr.Retry("k", func() (any, error) {
			i++
			return i, nil // always fresh
		})
		if err != nil {
			t.Fatal(err)
		}
		if seen[v.(int)] {
			t.Fatalf("duplicate %v", v)
		}
		seen[v.(int)] = true
	}
}

func TestRetryExhausts(t *testing.T) {
	tr := unique.New(5)
	// Generator always returns the same value -> collides after first accept.
	if _, err := tr.Retry("k", func() (any, error) { return 42, nil }); err != nil {
		t.Fatal(err)
	}
	_, err := tr.Retry("k", func() (any, error) { return 42, nil })
	if !errors.Is(err, unique.ErrExhausted) {
		t.Fatalf("want ErrExhausted, got %v", err)
	}
}

func TestRetryPropagatesGenError(t *testing.T) {
	tr := unique.New(5)
	boom := errors.New("boom")
	if _, err := tr.Retry("k", func() (any, error) { return nil, boom }); !errors.Is(err, boom) {
		t.Fatalf("want boom, got %v", err)
	}
}

func TestScopesAreIndependent(t *testing.T) {
	tr := unique.New(5)
	if _, err := tr.Retry("a", func() (any, error) { return 1, nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := tr.Retry("b", func() (any, error) { return 1, nil }); err != nil {
		t.Fatalf("same value in different scope should be allowed: %v", err)
	}
}

func TestReset(t *testing.T) {
	tr := unique.New(5)
	_, _ = tr.Retry("k", func() (any, error) { return 1, nil })
	tr.Reset()
	if _, err := tr.Retry("k", func() (any, error) { return 1, nil }); err != nil {
		t.Fatalf("after Reset value should be free: %v", err)
	}
}

func TestConcurrentRetry(t *testing.T) {
	tr := unique.New(100000)
	var wg sync.WaitGroup
	var mu sync.Mutex
	n := 0
	for g := range 8 {
		wg.Add(1)
		go func(base int) {
			defer wg.Done()
			for j := range 100 {
				_, err := tr.Retry("k", func() (any, error) {
					mu.Lock()
					n++
					v := n
					mu.Unlock()
					return fmt.Sprintf("%d-%d-%d", base, j, v), nil
				})
				if err != nil {
					t.Error(err)
				}
			}
		}(g)
	}
	wg.Wait()
}
