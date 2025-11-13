package corerepository

import (
	"context"

	"gorm.io/gorm"
)

type IExchangeRateValidatorRepository[T any] interface {
	IsDataSameForToday(db *gorm.DB, ctx context.Context, tenantCode string, entity T) error
}
