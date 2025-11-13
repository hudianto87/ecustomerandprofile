package infrastructureutilities

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConstructNewBackgroundContext(t *testing.T) {

	ctx := context.Background()
	ctx = context.WithValue(ctx, "CorrelationID", "12300000-0000-0000-0000-000000010001")
	ctx = context.WithValue(ctx, "TenantCode", "T0001")

	newCtx := ConstructNewBackgroundContext(ctx)

	assert.Equal(t, "12300000-0000-0000-0000-000000010001", newCtx.Value("CorrelationID"), "CorrelationID does not match")
	assert.Equal(t, "T0001", newCtx.Value("TenantCode"), "TenantCode does not match")
}
