package applicationservice

import (
	"context"
)

type IDataPublisher interface {
	Publish(ctx context.Context, chanel string, payload []byte) error
}
