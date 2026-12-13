package redisstorage

import (
	"github.com/redis/go-redis/v9"
)

const MenuKey = "menu:items"

type Redis struct {
	Client *redis.Client
}
