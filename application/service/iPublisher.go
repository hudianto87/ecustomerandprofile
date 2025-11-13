package applicationservice

import (
	coreevent "E-CustomerAndProfile-Service/core/events"
	"context"
)

type IPublisher interface {
	Publish(context.Context, coreevent.IEvent) error
}
