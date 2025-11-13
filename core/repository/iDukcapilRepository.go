package corerepository

import (
	"context"
)

type IDukcapilRepository[TParam any, TResult any] interface {
	Validate(ctx context.Context, param TParam) (TResult, error)
}
