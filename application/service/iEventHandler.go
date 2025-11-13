package applicationservice

import "context"

type IEventHandler[T any] interface {
	Handle(context.Context, T) error
}
