package corerepository

import (
	"context"
)

type IRemoteRepository[READ any, ENTITY any] interface {
	FetchAll(ctx context.Context, tenantCode string) ([]READ, error)
	FetchByID(ctx context.Context, tenantCode string, id string) (ENTITY, error)
	FetchByCode(ctx context.Context, tenantCode string, code string) (ENTITY, error)
}

type IRemoteMarketings[READ any, ENTITY any] interface {
	IRemoteRepository[READ, ENTITY]
	FetchAllByNIK(ctx context.Context, tenantCode string, nik string) ([]READ, error)
}
