// Package util provides various utility functions.
package util

import (
	"math/rand/v2"
)

// PickOne returns a random element from the given slice. It panics if the slice is empty.
// The choice is not cryptographically secure.
func PickOne[T any](items []T) T {
	//nolint:gosec // G404 For non-cryptographic purposes, math/rand is sufficient
	return items[rand.IntN(len(items))]
}

// PickOneOr returns a random element from the given slice, or defaultValue if the slice is empty.
// The choice is not cryptographically secure.
func PickOneOr[T any](items []T, defaultValue T) T {
	if len(items) == 0 {
		return defaultValue
	}

	return PickOne(items)
}
