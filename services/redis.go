package services

import (
	"context"
	"log"

	"github.com/go-redis/redis/v8"
)

var Redis *redis.Client

func InitRedis(addr string) {
	Redis = redis.NewClient(&redis.Options{
		Addr: addr,
	})
	if err := Redis.Ping(context.Background()).Err(); err != nil {
		log.Fatal("Redis connect error:", err)
	}
}
