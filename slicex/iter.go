// Package slicex provides extensions for slice operations.
package slicex

import (
	"slices"

	"github.com/min0625/go-exp/iterx"
)

// Map applies the mapper function to each element of the input slice
// and returns a new slice containing the results. The result is never nil.
func Map[T, V any](input []T, mapper func(T) V) []V {
	in := slices.Values(input)

	out := iterx.Map(in, func(t T) V {
		return mapper(t)
	})

	return slices.AppendSeq(make([]V, 0, len(input)), out)
}

// Filter returns a new slice containing only the elements that satisfy the filter function.
// It has the same type as the input, and is nil if no element satisfies the function.
func Filter[S ~[]T, T any](input S, filter func(T) bool) S {
	in := slices.Values(input)

	out := iterx.Filter(in, func(t T) bool {
		return filter(t)
	})

	return slices.Collect(out)
}
