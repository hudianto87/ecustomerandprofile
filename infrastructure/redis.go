package infrastructure

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"fmt"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
)

// var RDS *redis.ClusterClient
var RDS *redis.ClusterClient

func InitializeChannelEngine() {
	// redisClient := redis.NewClient(&redis.Options{
	// 	Addr:     infrastructureconfiguration.RedisAddr,
	// 	Password: infrastructureconfiguration.RedisPass,
	// 	DB:       infrastructureconfiguration.RedisDB,
	// })

	redisClient := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs:    []string{infrastructureconfiguration.RedisAddr},
		Password: infrastructureconfiguration.RedisPass,
	})

	if err := redisotel.InstrumentTracing(redisClient); err != nil {
		panic(err)
	}

	// Enable metrics instrumentation.
	if err := redisotel.InstrumentMetrics(redisClient); err != nil {
		panic(err)
	}

	RDS = redisClient

	fmt.Println("=== Load Cache, Pub/Sub Redis ===")
	fmt.Println("Channel Engine Is Running : ", RDS)
	fmt.Println("=== Load Cache, Pub/Sub Redis ===")
}
