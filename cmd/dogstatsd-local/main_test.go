package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/colorprofile"
)

func TestLoggerOptions(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	for _, debug := range []bool{false, true} {
		var out bytes.Buffer
		logger := getLogger(debug)
		logger.SetOutput(&out)
		logger.SetColorProfile(colorprofile.NoTTY)
		logger.SetTimeFunction(func(time.Time) time.Time { return now })
		logger.Debug("debug")
		logger.Info("info")

		got := out.String()
		if debug {
			stamp := now.Format(time.RFC3339)
			if !strings.HasPrefix(got, stamp+" DEBU <") || !strings.Contains(got, "> debug\n"+stamp+" INFO <") || !strings.HasSuffix(got, "> info\n") {
				t.Errorf("debug logger output = %q, want RFC3339 timestamps, level labels, and callers", got)
			}
		} else if want := "03:04:05 INFO info\n"; got != want {
			t.Errorf("default logger output = %q, want %q", got, want)
		}
	}
}
