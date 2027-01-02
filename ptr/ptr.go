// Package ptr provides utility functions for working with pointers.
package ptr

// New returns a pointer to the given value.
//
// With Go 1.26 or newer, prefer the equivalent new(v).
func New[T any](v T) *T {
	return &v
}

// Value returns the value pointed to by p, or the zero value of T if p is nil.
func Value[T any](p *T) T {
	if p == nil {
		return zero[T]()
	}

	return *p
}

// ValueOr returns the value pointed to by p or defaultValue if p is nil.
func ValueOr[T any](p *T, defaultValue T) T {
	if p == nil {
		return defaultValue
	}

	return *p
}

// Clone returns a pointer to a shallow copy of the value pointed to by p, or nil if p is nil.
func Clone[T any](p *T) *T {
	if p == nil {
		return nil
	}

	v := *p

	return &v
}

func zero[T any]() T {
	var zero T

	return zero
}
