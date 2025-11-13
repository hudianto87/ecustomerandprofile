package corerepository

import (
	"context"

	"gorm.io/gorm"
)

type IPendingRepository[T any] interface {
	Select(tx *gorm.DB, ctx context.Context, tenantCode string, tableName string, param QueryInfo) ([]T, int32, int32, int32, error)
	Find(tx *gorm.DB, ctx context.Context, tenantCode string, tableName string, id string) (T, error)
	Create(tx *gorm.DB, ctx context.Context, tableName string, operationInfo OperationInfo, entity T) (int64, error)
	Update(tx *gorm.DB, ctx context.Context, tableName string, operationInfo OperationInfo, entity T) error
	Delete(tx *gorm.DB, ctx context.Context, tenantCode string, tableName string, id string) error
}
