package corerepository

import (
	"context"

	"gorm.io/gorm"
)

type IRepositoryERV2[T any] interface {
	Select(tx *gorm.DB, ctx context.Context, tenantCode string, param QueryInfo) ([]T, int32, int32, int32, error)
	SelectNearest(tx *gorm.DB, ctx context.Context, tenantCode string, param QueryInfo) ([]T, int32, int32, int32, error)
	Find(tx *gorm.DB, ctx context.Context, tenantCode string, id int64) (T, error)
	Create(tx *gorm.DB, ctx context.Context, operationInfo OperationInfo, entity T) (int64, error)
	Update(tx *gorm.DB, ctx context.Context, operationInfo OperationInfo, entity T) error
	Delete(tx *gorm.DB, ctx context.Context, operationInfo OperationInfo, id int64) error
	CheckForDuplicate(tx *gorm.DB, entity T) (bool, error)
}
