// Package errorx provides extensions for error handling.
package errorx

import "errors"

// AsType finds the first error in err's tree that matches the type E, and if one is
// found, returns that error value and true. Otherwise, it returns the zero value of E
// and false.
//
// With Go 1.26 or newer, prefer the equivalent errors.AsType.
func AsType[E error](err error) (E, bool) {
	var e E

	if errors.As(err, &e) {
		return e, true
	}

	var zero E

	return zero, false
}

// Unwrapper is an interface for errors that can unwrap to a single error.
type Unwrapper interface {
	Unwrap() error
}

// MultiUnwrapper is an interface for errors that can unwrap to multiple errors.
type MultiUnwrapper interface {
	Unwrap() []error
}
