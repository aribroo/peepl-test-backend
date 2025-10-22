package redis

import (
	"context"
	"log"
	"time"

	"github.com/aribroo/test-backend/config"
	"github.com/go-redis/redis/v8"
)

var RDB *redis.Client
var Ctx = context.Background()

func InitRedis() {
	RDB = redis.NewClient(&redis.Options{
		Addr:     config.GetEnv("REDIS_ADDR", "localhost:6379"),
		Password: config.GetEnv("REDIS_PASSWORD", ""),
		DB:       0,
	})

	_, err := RDB.Ping(Ctx).Result()
	if err != nil {
		log.Fatal("Failed to connect Redis:", err)
	}
	log.Println("Redis connected successfully")
}

func Set(key string, value interface{}, ttl time.Duration) {
	RDB.Set(Ctx, key, value, ttl)
}

func Get(key string) (string, error) {
	return RDB.Get(Ctx, key).Result()
}

func Delete(key string) {
	RDB.Del(Ctx, key)
}
