package corerepository

import (
	"context"
)

type IEraseRepository[T any] interface {
	Erase(ctx context.Context, tenantCode string, id int64) error
}
