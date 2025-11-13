package corerepository

import (
	"context"
)

type IRejectRepository[T any] interface {
	Create(ctx context.Context, operationInfo OperationInfo, entity T) error
}
