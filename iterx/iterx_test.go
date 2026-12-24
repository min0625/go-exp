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

func TestMap2_stopsEarly(t *testing.T) {
	t.Parallel()

	calls := 0
	mapped := iterx.Map2(slices.All([]string{"a", "b", "c"}), func(i int, s string) (string, int) {
		calls++

		return s, i
	})

	for s := range mapped {
		if s == "b" {
			break
		}
	}

	if calls != 2 {
		t.Errorf("mapper ran %d times, want 2", calls)
	}
}

func TestFilter2_stopsEarly(t *testing.T) {
	t.Parallel()

	calls := 0
	filtered := iterx.Filter2(slices.All([]string{"a", "b", "c"}), func(i int, _ string) bool {
		calls++

		return i > 0
	})

	for range filtered {
		break
	}

	if calls != 2 {
		t.Errorf("filter ran %d times, want 2", calls)
	}
}

func TestTake(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		n            int
		want         []int
		wantProduced int
	}{
		"negative":         {n: -1, want: nil, wantProduced: 0},
		"zero":             {n: 0, want: nil, wantProduced: 0},
		"fewer than input": {n: 2, want: []int{1, 2}, wantProduced: 2},
		"same as input":    {n: 3, want: []int{1, 2, 3}, wantProduced: 3},
		"more than input":  {n: 9, want: []int{1, 2, 3}, wantProduced: 3},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			seq, produced := counted(3)

			if got := slices.Collect(iterx.Take(seq, tt.n)); !slices.Equal(got, tt.want) {
				t.Errorf("Take(%d) = %v, want %v", tt.n, got, tt.want)
			}

			if *produced != tt.wantProduced {
				t.Errorf("input produced %d values, want %d", *produced, tt.wantProduced)
			}
		})
	}
}

func TestTake_stopsEarly(t *testing.T) {
	t.Parallel()

	seq, produced := counted(5)

	for range iterx.Take(seq, 3) {
		break
	}

	if *produced != 1 {
		t.Errorf("input produced %d values, want 1", *produced)
	}
}

// Each iteration must count from n again.
func TestTake_reusable(t *testing.T) {
	t.Parallel()

	taken := iterx.Take(slices.Values([]int{1, 2, 3}), 2)

	for range 2 {
		if got, want := slices.Collect(taken), []int{1, 2}; !slices.Equal(got, want) {
			t.Errorf("Take() = %v, want %v", got, want)
		}
	}
}
