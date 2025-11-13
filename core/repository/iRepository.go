package corerepository

import (
	"context"
)

type IRepository[T any] interface {
	Select(ctx context.Context, tenantCode string, param QueryInfo) ([]T, int32, int32, int32, error)
	Find(ctx context.Context, tenantCode string, id int64) (T, error)
	FindByCode(ctx context.Context, tenantCode string, code string) (T, error)
	Create(ctx context.Context, operationInfo OperationInfo, entity T) (int64, error)
	Update(ctx context.Context, operationInfo OperationInfo, entity T) error
	Delete(ctx context.Context, operationInfo OperationInfo, id int64) error
}
