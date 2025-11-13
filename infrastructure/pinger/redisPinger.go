package infrastructurepinger

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type RedisPinger struct {
	rds *redis.ClusterClient
}

func NewRedisPinger(rds *redis.ClusterClient) *RedisPinger {
	return &RedisPinger{rds}
}

func (p *RedisPinger) Ping(ctx context.Context) error {
	_, err := p.rds.Ping(ctx).Result()
	return err
}
