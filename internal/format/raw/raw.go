package raw

import (
	"fmt"

	"charm.land/log/v2"
	"github.com/mroyme/dogstatsd-local/v2/internal/messages"
)

type Handler struct {
	Logger *log.Logger
}

func (h *Handler) New() messages.OutputHandler {
	return func(msg messages.DogStatsDMessage) error {
		if data := msg.Data(); data != nil {
			fmt.Println(string(data))
		}
		return nil
	}
}
