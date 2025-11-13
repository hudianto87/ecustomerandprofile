package infrastructureutilities

import (
	corerepository "E-CustomerAndProfile-Service/core/repository"
	"context"
)

func GenerateKeyAllPrefix(prefix string, tenantCode string) string {
	return prefix + "." + tenantCode
}

func GenerateKey(ctx context.Context, prefix string, tenantCode string, param corerepository.QueryInfo) string {
	key := prefix + "." + tenantCode + ".[" + param.Sort + "][" + param.Filter + "][" + param.Search + "]"

	return key
}
