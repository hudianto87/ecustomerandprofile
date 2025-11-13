package applicationservice

import "context"

type IEventDispatcher[T any] interface {
	Dispatch(context.Context, any)
}
