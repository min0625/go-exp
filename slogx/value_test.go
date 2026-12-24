package slogx_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/min0625/go-exp/slogx"
)

func TestFuncValuer_runsOnlyWhenLogged(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	calls := 0
	valuer := slogx.FuncValuer(func() slog.Value {
		calls++

		return slog.StringValue("computed")
	})

	logger.Debug("disabled", "key", valuer)

	if calls != 0 {
		t.Errorf("function ran %d times for a disabled level, want 0", calls)
	}

	logger.Info("enabled", "key", valuer)

	if calls != 1 {
		t.Errorf("function ran %d times for an enabled level, want 1", calls)
	}

	if got, want := buf.String(), "key=computed"; !strings.Contains(got, want) {
		t.Errorf("log output %q does not contain %q", got, want)
	}
}
