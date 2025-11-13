package corerepository

import (
	"context"

	"gorm.io/gorm"
)

type IMappingAccountCustomer[T any] interface {
	Upsert(tx *gorm.DB, ctx context.Context, operationInfo OperationInfo, entity T) (T ,error)
}