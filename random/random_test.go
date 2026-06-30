package random_test

import (
	"testing"

	"github.com/martin3zra/faker/random"
)

func TestNewSourceDeterministic(t *testing.T) {
	a, b := random.NewSource(5), random.NewSource(5)
	for range 100 {
		if a.Uint64() != b.Uint64() {
			t.Fatal("same seed diverged")
		}
	}
}

func TestIntnRange(t *testing.T) {
	s := random.NewSource(1)
	for range 1000 {
		if v := random.Intn(s, 10); v < 0 || v >= 10 {
			t.Fatalf("Intn out of range: %d", v)
		}
	}
}

func TestIntRangeSwapsBounds(t *testing.T) {
	s := random.NewSource(1)
	for range 1000 {
		if v := random.IntRange(s, 65, 18); v < 18 || v > 65 {
			t.Fatalf("IntRange out of range: %d", v)
		}
	}
}

func TestFloat64Unit(t *testing.T) {
	s := random.NewSource(1)
	for range 1000 {
		if v := random.Float64(s); v < 0 || v >= 1 {
			t.Fatalf("Float64 out of [0,1): %v", v)
		}
	}
}

func TestPick(t *testing.T) {
	s := random.NewSource(1)
	xs := []string{"a", "b", "c"}
	seen := map[string]bool{}
	for range 200 {
		seen[random.Pick(s, xs)] = true
	}
	if len(seen) != 3 {
		t.Fatalf("Pick did not cover all elements: %v", seen)
	}
}

func TestIntnPanicsOnNonPositive(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on Intn(_,0)")
		}
	}()
	random.Intn(random.NewSource(1), 0)
}
