package middleware

import (
	"github.com/gin-gonic/gin"

	"github.com/redis/go-redis/v9"
	"github.com/ulule/limiter/v3"
	limGin "github.com/ulule/limiter/v3/drivers/middleware/gin"
	limRedis "github.com/ulule/limiter/v3/drivers/store/redis"
)

func NewLoginRateLimit(
	client *redis.Client,
) (gin.HandlerFunc, error) {

	// 5 requests per minute
	rate, err := limiter.NewRateFromFormatted("5-M")
	if err != nil {
		return nil, err
	}

	// Redis Store
	store, err := limRedis.NewStoreWithOptions(
		client,
		limiter.StoreOptions{
			Prefix: "paytrack:ratelimit:login",
		},
	)
	if err != nil {
		return nil, err
	}

	// Limiter
	instance := limiter.New(store, rate)

	// Gin Middleware
	return limGin.NewMiddleware(instance), nil
}
