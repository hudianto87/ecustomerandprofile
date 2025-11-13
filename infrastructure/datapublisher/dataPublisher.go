package infrastructuredatapublisher

import (
	applicationservice "E-CustomerAndProfile-Service/application/service"
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
)

type DataPublisher struct {
	rds    *redis.ClusterClient
	logger applicationservice.ILogger
}

func NewDataPublisher(redisClient *redis.ClusterClient, logger applicationservice.ILogger) *DataPublisher {
	return &DataPublisher{redisClient, logger}
}

func (pub *DataPublisher) Publish(ctx context.Context, chanel string, payload []byte) (err error) {
	// Use the global TracerProvider.
	tr := otel.Tracer("infrastructuredatapublisher-ProduDataPublisherctDataPublisher")
	ctx, span := tr.Start(ctx, "Publish")
	defer span.End()

	correlationID := ""
	if v := ctx.Value("CorrelationID"); v != nil {
		correlationID = v.(string)
	}

	defer func() {
		if err := recover(); err != nil {
			pub.logger.Info("DataPublisher.Publish()", correlationID, "Panic Recover()", "Error", err)

			err = fmt.Errorf("panic attact with reason %v ", err)
		}
	}()

	if err = pub.rds.Publish(ctx, chanel, payload).Err(); err != nil {
		pub.logger.Error("DataPublisher.Publish()", correlationID, "Publish()", "Error", err)
		return err
	}
	return
}
