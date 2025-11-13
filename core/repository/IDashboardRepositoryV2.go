package corerepository

import (
	"context"

	"gorm.io/gorm"
)

type IDashboardRepository[T any] interface {
	CountData(tx *gorm.DB, ctx context.Context, tenantCode string, param QueryInfo) (T, error)
}
