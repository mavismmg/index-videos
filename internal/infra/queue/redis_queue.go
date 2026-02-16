package queue

import (
	"context"
	"time"

	"streaming/internal/ports"

	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	Rdb *redis.Client
	Key string
}

func NewRedisQueue(rdb *redis.Client, key string) ports.Queue {
	return &RedisQueue{Rdb: rdb, Key: key}
}

func (q *RedisQueue) Enqueue(url string) error {
	ctx := context.Background()
	return q.Rdb.LPush(ctx, q.Key, url).Err()
}

func (q *RedisQueue) Dequeue(ctx context.Context) (string, error) {
	// BRPop blocks until an item is available or context canceled
	res, err := q.Rdb.BRPop(ctx, 0*time.Second, q.Key).Result()
	if err != nil {
		return "", err
	}
	if len(res) > 1 {
		return res[1], nil
	}
	return "", nil
}
