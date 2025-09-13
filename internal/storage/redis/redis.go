package redis

import (
	"context"
	"encoding/json"
	"time"

	redis "github.com/go-redis/redis/v8"
)

type RedisStore struct {
	client *redis.Client
	ctx    context.Context
}

func NewStorage(addr string) (*RedisStore, error) {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	ctx := context.Background()

	_, err := client.Ping(ctx).Result()
	if err != nil {
		return nil, err
	}

	return &RedisStore{client: client, ctx: ctx}, nil
}

func (r *RedisStore) SetURL(shortCode string, url interface{}, expiration time.Duration) error {
	jsonData, err := json.Marshal(url)
	if err != nil {
		return err
	}
	return r.client.Set(r.ctx, "url:"+shortCode, jsonData, expiration).Err()
}

func (r *RedisStore) GetURLByShortCode(shortCode string) (string, error) {
	return r.client.Get(r.ctx, "url:"+shortCode).Result()
}

func (r *RedisStore) IncrementCounter(shortCode string) error {
	return r.client.Incr(r.ctx, "counter:"+shortCode).Err()
}

func (r *RedisStore) GetCounter(shortCode string) (int64, error) {
	return r.client.Get(r.ctx, "counter:"+shortCode).Int64()
}
