package corerepository

import (
	"context"
)

type IRemoteBackendForFrontendRepository[T any] interface {
	Find(ctx context.Context, tenantCode string, pageName string) ([]T, error)
}
