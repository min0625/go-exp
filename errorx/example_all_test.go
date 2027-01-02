package errorx_test

import (
	"fmt"

	"github.com/min0625/go-exp/errorx"
)

func ExampleAll() {
	err := fmt.Errorf("save: %w, %w", &myError{code: 1}, &myError{code: 2})

	for e := range errorx.All(err) {
		fmt.Println(e)
	}

	// Output:
	// save: code=1, code=2
	// code=1
	// code=2
}
