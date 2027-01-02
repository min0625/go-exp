package errorx_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/min0625/go-exp/errorx"
)

func TestAsType(t *testing.T) {
	t.Parallel()

	first, second := &myError{code: 1}, &myError{code: 2}

	tests := map[string]struct {
		err  error
		want *myError
	}{
		"nil":             {err: nil, want: nil},
		"no match":        {err: errors.New("plain"), want: nil},
		"itself":          {err: first, want: first},
		"wrapped twice":   {err: fmt.Errorf("b: %w", fmt.Errorf("a: %w", first)), want: first},
		"first of joined": {err: errors.Join(errors.New("plain"), first, second), want: first},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, ok := errorx.AsType[*myError](tt.err)
			if got != tt.want || ok != (tt.want != nil) {
				t.Errorf("AsType() = %v, %t, want %v, %t", got, ok, tt.want, tt.want != nil)
			}
		})
	}
}
