package slicex_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/min0625/go-exp/slicex"
)

func TestMap_empty(t *testing.T) {
	t.Parallel()

	for name, input := range map[string][]int{"nil": nil, "empty": {}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := slicex.Map(input, strconv.Itoa)
			if got == nil || len(got) != 0 {
				t.Errorf("Map() = %#v, want an empty non-nil slice", got)
			}
		})
	}
}

// A short slice of a large array must not make Map allocate for the whole array.
func TestMap_capacityFollowsLength(t *testing.T) {
	t.Parallel()

	input := make([]int, 3, 1000)

	got := slicex.Map(input, strconv.Itoa)
	if cap(got) != len(input) {
		t.Errorf("cap(Map()) = %d, want %d", cap(got), len(input))
	}
}

func TestFilter_noMatch(t *testing.T) {
	t.Parallel()

	for name, input := range map[string][]int{"nil": nil, "empty": {}, "none match": {1, 3}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := slicex.Filter(input, func(n int) bool { return n%2 == 0 })
			if got != nil {
				t.Errorf("Filter() = %#v, want nil", got)
			}
		})
	}
}

func TestFilter_keepsInput(t *testing.T) {
	t.Parallel()

	input := []int{1, 2, 3, 4}

	got := slicex.Filter(input, func(n int) bool { return n%2 == 0 })
	got[0] = 100

	if want := []int{1, 2, 3, 4}; !slices.Equal(input, want) {
		t.Errorf("input after Filter() = %v, want %v", input, want)
	}
}

type numbers []int

func (n numbers) sum() int {
	total := 0
	for _, v := range n {
		total += v
	}

	return total
}

// The result must have the type of the input, so that its methods can be called.
func TestFilter_keepsType(t *testing.T) {
	t.Parallel()

	got := slicex.Filter(numbers{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 }).sum()
	if got != 6 {
		t.Errorf("sum of Filter() = %d, want 6", got)
	}
}
