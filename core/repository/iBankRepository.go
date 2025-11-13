package corerepository

import (
	"context"
)

type IBankRepository[TResultFind any, TResultUnregister any] interface {
	Find(ctx context.Context, cif string, tenantCode string) (TResultFind, error)
	Unregister(ctx context.Context, accountNumber string) (TResultUnregister, error)
}
