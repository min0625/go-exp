package errorx_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/min0625/go-exp/errorx"
)

// node is an error with any number of children, nil ones included. It records in visited
// each time errors.Is examines it.
type node struct {
	name     string
	children []error
	visited  *[]string
}

func (n *node) Error() string { return n.name }

func (n *node) Unwrap() []error { return n.children }

func (n *node) Is(error) bool {
	*n.visited = append(*n.visited, n.name)

	return false
}

func TestAll(t *testing.T) {
	t.Parallel()

	a, b, c := &myError{code: 1}, &myError{code: 2}, &myError{code: 3}
	wrapA := fmt.Errorf("wrap: %w", a)
	inner := errors.Join(wrapA, b)
	outer := errors.Join(inner, c)
	wrapNil := fmt.Errorf("wrap: %w", nil)

	tests := map[string]struct {
		err  error
		want []error
	}{
		"nil":         {err: nil, want: nil},
		"single":      {err: a, want: []error{a}},
		"wrapped":     {err: wrapA, want: []error{wrapA, a}},
		"nested join": {err: outer, want: []error{outer, inner, wrapA, a, b, c}},
		"wraps nil":   {err: wrapNil, want: []error{wrapNil}},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := slices.Collect(errorx.All(tt.err)); !slices.Equal(got, tt.want) {
				t.Errorf("All() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAll_sameOrderAsErrorsIs(t *testing.T) {
	t.Parallel()

	var visited []string

	newNode := func(name string, children ...error) error {
		return &node{name: name, children: children, visited: &visited}
	}

	err := newNode("a", newNode("b", newNode("c"), nil, newNode("d")), newNode("e"))

	if errors.Is(err, errors.New("absent")) {
		t.Fatal("errors.Is() = true, want false so that it visits the whole tree")
	}

	var got []string
	for e := range errorx.All(err) {
		got = append(got, e.Error())
	}

	if !slices.Equal(got, visited) {
		t.Errorf("All() visited %q, errors.Is visited %q", got, visited)
	}
}

func TestAll_stopsEarly(t *testing.T) {
	t.Parallel()

	err := errors.Join(
		fmt.Errorf("wrap: %w", &myError{code: 1}),
		&myError{code: 2},
	)

	// Stop at every depth: ranging panics if a sequence continues after its loop has ended.
	for limit := 1; limit <= 4; limit++ {
		var got []error

		for e := range errorx.All(err) {
			got = append(got, e)

			if len(got) == limit {
				break
			}
		}

		if len(got) != limit {
			t.Errorf("visited %d errors, want %d", len(got), limit)
		}
	}
}
