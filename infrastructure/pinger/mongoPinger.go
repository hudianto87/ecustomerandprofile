package infrastructurepinger

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
)

type MongoPinger struct {
	mongo *mongo.Client
}

func NewMongoPinger(mongo *mongo.Client) *MongoPinger {
	return &MongoPinger{mongo}
}

func (p *MongoPinger) Ping(ctx context.Context) error {
	err := p.mongo.Ping(ctx, nil)
	return err
}
