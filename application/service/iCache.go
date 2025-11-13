package applicationservice

import (
	corerepository "E-CustomerAndProfile-Service/core/repository"
	"context"
)

type ICache[T any] interface {
	Set(context.Context, corerepository.QueryInfo, []T)
	Get(context.Context, corerepository.QueryInfo) ([]T, error)
	Delete(context.Context) error
}
