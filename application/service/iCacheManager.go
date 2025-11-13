package applicationservice

import (
	"context"
)

const CACHE_TYPE_PENDING = "p"

const CACHE_TYPE_MAIN = "md"
const CACHE_TYPE_MAIN_CUSTOMERINDIVIDU = "mcd"
const CACHE_TYPE_MAIN_CUSTOMERINSTITUTION = "mci"

const CACHE_TYPE_READ = "r"

type ICacheManager interface {
	Delete(ctx context.Context, cacheType string, tenantCode string) error
}
