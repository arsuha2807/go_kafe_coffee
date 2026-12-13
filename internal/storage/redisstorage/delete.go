package redisstorage

import (
	"context"
)

func (cache Redis) Delete(ctx context.Context) error {
	return cache.Client.Del(ctx, MenuKey).Err()
}
