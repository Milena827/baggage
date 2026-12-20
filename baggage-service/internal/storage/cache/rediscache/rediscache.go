package rediscache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"baggage-service/internal/models"

	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(addr, password string, db int) *RedisCache {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &RedisCache{client: client}
}

func (c *RedisCache) GetBaggage(ctx context.Context, id uint64) (*models.BaggageInfo, error) {
	val, err := c.client.Get(ctx, fmt.Sprintf("baggage:%d", id)).Result()
	if err == redis.Nil {
		return nil, nil // Кэш пуст, это не ошибка
	}
	if err != nil {
		return nil, errors.Wrap(err, "ошибка чтения из redis")
	}

	var info models.BaggageInfo
	if err := json.Unmarshal([]byte(val), &info); err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга json из redis")
	}
	return &info, nil
}

func (c *RedisCache) SetBaggage(ctx context.Context, info *models.BaggageInfo) error {
	data, err := json.Marshal(info)
	if err != nil {
		return errors.Wrap(err, "ошибка маршалинга в json")
	}
	// Сохраняем на 10 минут
	err = c.client.Set(ctx, fmt.Sprintf("baggage:%d", info.ID), data, 10*time.Minute).Err()
	if err != nil {
		return errors.Wrap(err, "ошибка записи в redis")
	}
	return nil
}

func (c *RedisCache) DeleteBaggage(ctx context.Context, id uint64) error {
	return c.client.Del(ctx, fmt.Sprintf("baggage:%d", id)).Err()
}

func (c *RedisCache) Close() error {
	return c.client.Close()
}
