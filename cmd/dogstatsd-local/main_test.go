package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
)

func TestLoggerLevelLabels(t *testing.T) {
	var out bytes.Buffer
	logger := getLogger(true)
	logger.SetOutput(&out)
	logger.SetColorProfile(colorprofile.NoTTY)
	logger.SetReportTimestamp(false)
	logger.SetReportCaller(false)
	logger.Debug("debug")
	logger.Info("info")

	for _, label := range []string{"DEBU", "INFO"} {
		if !strings.Contains("\n"+out.String(), "\n"+label+" ") {
			t.Errorf("logger output = %q, want level label %q", out.String(), label)
		}
	}
}
