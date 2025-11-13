package infrastructure

import (
	"context"
)

func Initialize() {
	InitializeConfiguration()
	InitializeTracer()
	InitializeZap()
	InitializeValidator()
}

func CloseAll(ctx context.Context) {
	ZAPLOGGER.Sync()
	CloseTracer(ctx)
}
