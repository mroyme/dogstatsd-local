package pretty

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	catppuccin "github.com/catppuccin/go"
	"github.com/charmbracelet/colorprofile"
	"github.com/mroyme/dogstatsd-local/v2/internal/messages"
)

func TestPrettyOutputToNonTerminal(t *testing.T) {
	originalWriter := lipgloss.Writer
	t.Cleanup(func() { lipgloss.Writer = originalWriter })
	var out bytes.Buffer
	lipgloss.Writer = colorprofile.NewWriter(&out, []string{"TERM=xterm-256color", "COLORTERM=truecolor"})

	h := Handler{Theme: catppuccin.Mocha, NameWidth: 50, ValueWidth: 15}
	write := h.New()
	for _, msg := range []messages.DogStatsDMessage{
		messages.DogStatsDMetric{MetricType: messages.CountMetricType, Namespace: "app", Name: "hits", FloatValue: 2, Tags: []string{"env:test"}},
		messages.DogStatsDServiceCheck{Name: "health", Hostname: "localhost", Message: "ready", Tags: []string{"env:test"}},
		messages.DogStatsDEvent{AlertType: messages.EventAlertTypeWarning, Title: "deploy", Text: "started", Tags: []string{"env:test"}},
	} {
		if err := write(msg); err != nil {
			t.Fatal(err)
		}
	}

	want := fmt.Sprintf("%-11s%-50s%-15s%s\n%-11s%-50s%s\n%-11s%-50s%s\n",
		"COUNT", "app | hits", "2.00", "env:test",
		"OK", "health", "localhost ready env:test",
		"WARN", "deploy", "started env:test",
	)
	if got := out.String(); got != want {
		t.Errorf("pretty output = %q, want %q", got, want)
	}
}

func TestPrettyPaletteColors(t *testing.T) {
	for _, theme := range []catppuccin.Flavour{catppuccin.Latte, catppuccin.Mocha} {
		t.Run(theme.Name(), func(t *testing.T) {
			h := Handler{Theme: theme}
			got := h.StyledEventText(messages.DogStatsDEvent{Text: "started"})
			r, g, b, _ := theme.Subtext1().RGBA()
			want := fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r>>8, g>>8, b>>8)
			if !strings.Contains(got, want) {
				t.Errorf("styled event text = %q, want foreground %q", got, want)
			}
		})
	}
}
