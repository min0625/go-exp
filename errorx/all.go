package errorx

import "iter"

// All returns a sequence over err and every error it wraps, in the order that errors.Is
// and errors.As examine them: err itself, then a depth-first traversal of its children.
// The sequence is empty if err is nil.
//
// Use it to look at every match in a tree, where errors.As stops at the first one.
func All(err error) iter.Seq[error] {
	return func(yield func(error) bool) {
		walk(err, yield)
	}
}

// walk reports whether the traversal should continue.
func walk(err error, yield func(error) bool) bool {
	if err == nil {
		return true
	}

	if !yield(err) {
		return false
	}

	//nolint:errorlint // errors.As would skip levels; the walk needs err itself, one level at a time
	switch e := err.(type) {
	case Unwrapper:
		return walk(e.Unwrap(), yield)
	case MultiUnwrapper:
		for _, child := range e.Unwrap() {
			if !walk(child, yield) {
				return false
			}
		}
	}

	return true
}
