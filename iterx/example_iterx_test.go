package iterx_test

import (
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/min0625/go-exp/iterx"
)

func ExampleMap() {
	seq := slices.Values([]int{1, 2, 3})
	mapped := iterx.Map(seq, func(x int) string {
		return strconv.Itoa(x * 2)
	})

	fmt.Println(slices.Collect(mapped))

	// Output:
	// [2 4 6]
}

func ExampleFilter() {
	seq := slices.Values([]int{1, 2, 3, 4, 5})
	filtered := iterx.Filter(seq, func(x int) bool {
		return x%2 == 0
	})

	fmt.Println(slices.Collect(filtered))

	// Output:
	// [2 4]
}

func ExampleMap2() {
	seq := slices.All([]string{"a", "b"})
	swapped := iterx.Map2(seq, func(i int, s string) (string, int) {
		return s, i
	})

	for s, i := range swapped {
		fmt.Println(s, i)
	}

	// Output:
	// a 0
	// b 1
}

func ExampleFilter2() {
	stock := map[string]int{"apple": 3, "banana": 0, "cherry": 7}
	inStock := iterx.Filter2(maps.All(stock), func(_ string, n int) bool {
		return n > 0
	})

	fmt.Println(maps.Collect(inStock))

	// Output:
	// map[apple:3 cherry:7]
}

func ExampleTake() {
	naturals := func(yield func(int) bool) {
		for n := 0; ; n++ {
			if !yield(n) {
				return
			}
		}
	}

	fmt.Println(slices.Collect(iterx.Take(naturals, 3)))

	// Output:
	// [0 1 2]
}
