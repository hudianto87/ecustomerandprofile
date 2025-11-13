package applicationservice

import (
	"context"
)

type IPendingCache[T any] interface {
	Set(context.Context, []T)
	Get(context.Context) ([]T, error)
	Delete(context.Context) error
}
