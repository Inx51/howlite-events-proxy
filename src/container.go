package main

import (
	"context"

	"github.com/inx51/howlite-events-proxy/configuration"
	"github.com/inx51/howlite-events-proxy/events"
)

type Container struct {
	eventListener *events.EventListener
}

func NewContainer() *Container {
	return &Container{}
}

func (container *Container) SetupEventListener(ctx context.Context, configuration configuration.Configuration) {
	container.eventListener = events.NewEventListener(ctx, configuration.EVENT_LISTENER.EVENT_LISTENER_ENDPOINT)
}
