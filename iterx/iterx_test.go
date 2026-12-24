package iterx_test

import (
	"iter"
	"slices"
	"testing"

	"github.com/min0625/go-exp/iterx"
)

// counted returns a sequence over 1..n and a pointer to how many values it has produced.
func counted(n int) (iter.Seq[int], *int) {
	produced := 0

	return func(yield func(int) bool) {
		for i := range n {
			produced++

			if !yield(i + 1) {
				return
			}
		}
	}, &produced
}

func TestMap_stopsEarly(t *testing.T) {
	t.Parallel()

	seq, produced := counted(5)

	for v := range iterx.Map(seq, func(n int) int { return n * 10 }) {
		if v == 20 {
			break
		}
	}

	if *produced != 2 {
		t.Errorf("input produced %d values, want 2", *produced)
	}
}

func TestFilter_stopsEarly(t *testing.T) {
	t.Parallel()

	seq, produced := counted(5)

	for range iterx.Filter(seq, func(n int) bool { return n%2 == 0 }) {
		break
	}

	if *produced != 2 {
		t.Errorf("input produced %d values, want 2", *produced)
	}
}

func TestLazy(t *testing.T) {
	t.Parallel()

	seq, produced := counted(5)

	mapped := iterx.Map(seq, func(n int) int { return n })
	filtered := iterx.Filter(mapped, func(int) bool { return true })

	if *produced != 0 {
		t.Fatalf("input produced %d values before iteration, want 0", *produced)
	}

	if got, want := slices.Collect(filtered), []int{1, 2, 3, 4, 5}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
