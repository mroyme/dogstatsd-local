package pretty

import (
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
	catppuccin "github.com/catppuccin/go"
	"github.com/mroyme/dogstatsd-local/v2/internal/messages"
)

// joinTrailing joins non-empty styled fields with spaces.
func joinTrailing(fields ...string) string {
	var parts []string
	for _, f := range fields {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, " ")
}

type Handler struct {
	Logger     *log.Logger
	Theme      catppuccin.Flavour
	NameWidth  int
	ValueWidth int
}

func (h *Handler) New() messages.OutputHandler {
	return func(msg messages.DogStatsDMessage) error {
		var str string
		switch msg.Type() {
		case messages.MetricMessageType:
			metric, ok := msg.(messages.DogStatsDMetric)
			if !ok {
				return nil
			}
			str = h.StyledMetricType(metric)
			str += h.StyledMetricName(metric, h.NameWidth)
			str += h.StyledMetricValue(metric, h.ValueWidth)
			str += h.StyledTags(metric.Tags)

		case messages.ServiceCheckMessageType:
			sc, ok := msg.(messages.DogStatsDServiceCheck)
			if !ok {
				return nil
			}
			str = h.StyledServiceCheckStatus(sc)
			str += h.StyledServiceCheckName(sc, h.NameWidth)
			str += joinTrailing(
				h.StyledServiceCheckHostname(sc),
				h.StyledServiceCheckMessage(sc),
				h.StyledTags(sc.Tags),
			)

		case messages.EventMessageType:
			ev, ok := msg.(messages.DogStatsDEvent)
			if !ok {
				return nil
			}
			str = h.StyledEventAlertType(ev)
			str += h.StyledEventTitle(ev, h.NameWidth)
			str += joinTrailing(
				h.StyledEventText(ev),
				h.StyledTags(ev.Tags),
			)
		default:
			return nil
		}

		// Keep processing metrics if writing to stdout fails.
		_, _ = lipgloss.Println(str)
		return nil
	}
}

// StyledTags renders message tags in a muted italic style with automatic spacing.
func (h *Handler) StyledTags(tags []string) string {
	style := lipgloss.NewStyle().
		Foreground(h.Theme.Overlay0()).
		Italic(true)
	return style.SetString(tags...).Render()
}
