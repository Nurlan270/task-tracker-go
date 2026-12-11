package kafka

import (
	"context"
	"fmt"
)

type EventHandler interface {
	Handle(ctx context.Context, data EventData) error
}

type Dispatcher struct {
	handlers map[string]EventHandler
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		handlers: make(map[string]EventHandler),
	}
}

// Register registers new EventHandler referencing passed event type.
//
// NOTE: This method is not thread safe, and should be called before dispatching any events.
func (d *Dispatcher) Register(eventType string, handler EventHandler) {
	d.handlers[eventType] = handler
}

// Dispatch dispatches passed event by determining its event type and calling the appropriate handler.
func (d *Dispatcher) Dispatch(ctx context.Context, event *EventEnvelope) error {
	handler, ok := d.handlers[event.Type]
	if !ok {
		return fmt.Errorf("unknown event type: %s", event.Type)
	}

	return handler.Handle(ctx, event.Data)
}
