package events

import "context"

type EventListener struct {
}

func NewEventListener(ctx context.Context, endpoint string) *EventListener {
	return &EventListener{}
}
