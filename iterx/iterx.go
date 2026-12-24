// Package iterx provides extensions for iterator operations.
package iterx

import (
	"iter"
)

// Map applies the mapper function to each element of the input sequence
// and returns a new sequence containing the results.
func Map[T, V any](input iter.Seq[T], mapper func(T) V) iter.Seq[V] {
	return func(yield func(V) bool) {
		input(func(item T) bool {
			return yield(mapper(item))
		})
	}
}

// Filter returns a new sequence containing only the elements that satisfy the filter function.
func Filter[T any](input iter.Seq[T], filter func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		input(func(item T) bool {
			if filter(item) {
				return yield(item)
			}

			return true
		})
	}
}

// Map2 applies the mapper function to each pair of the input sequence
// and returns a new sequence containing the resulting pairs.
func Map2[K, V, K2, V2 any](input iter.Seq2[K, V], mapper func(K, V) (K2, V2)) iter.Seq2[K2, V2] {
	return func(yield func(K2, V2) bool) {
		input(func(key K, value V) bool {
			return yield(mapper(key, value))
		})
	}
}

// Filter2 returns a new sequence containing only the pairs that satisfy the filter function.
func Filter2[K, V any](input iter.Seq2[K, V], filter func(K, V) bool) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		input(func(key K, value V) bool {
			if filter(key, value) {
				return yield(key, value)
			}

			return true
		})
	}
}

// Take returns a new sequence containing at most the first n elements of the input sequence.
// It stops the input right after the last of them, so it is safe on an infinite sequence.
// The result is empty if n is zero or negative.
func Take[T any](input iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}

		remaining := n

		input(func(item T) bool {
			remaining--

			return yield(item) && remaining > 0
		})
	}
}
