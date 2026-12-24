package util_test

import (
	"slices"
	"testing"

	"github.com/min0625/go-exp/util"
)

func TestPickOne(t *testing.T) {
	t.Parallel()

	items := []string{"a", "b", "c"}
	seen := map[string]bool{}

	// The chance that 1000 picks miss one of three items is below 1e-175.
	for range 1000 {
		got := util.PickOne(items)
		if !slices.Contains(items, got) {
			t.Fatalf("PickOne() = %q, which is not in %q", got, items)
		}

		seen[got] = true
	}

	if len(seen) != len(items) {
		t.Errorf("PickOne() returned %d distinct items, want %d", len(seen), len(items))
	}
}

func TestPickOne_emptyPanics(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Error("PickOne() did not panic on an empty slice")
		}
	}()

	util.PickOne([]string{})
}
