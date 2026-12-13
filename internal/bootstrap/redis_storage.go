package bootstrap

import (
	"coffee/config"
	"coffee/internal/storage/redisstorage"

	"github.com/redis/go-redis/v9"
)

func InitRedisStorage(cfg config.Config) redisstorage.Redis {
	client := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	return redisstorage.Redis{Client: client}
}
