package applicationservice

import "context"

type ISynchronizer[T any] interface {
	Sync(ctx context.Context, tenantCode string, data T)
}
