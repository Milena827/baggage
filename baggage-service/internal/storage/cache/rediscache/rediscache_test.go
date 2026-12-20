package rediscache

import (
	"context"
	"fmt"
	"testing"
	"time"

	"baggage-service/internal/models"
)

func TestNewRedisCache(t *testing.T) {
	cache := NewRedisCache("localhost:6379", "", 0)

	if cache == nil {
		t.Fatal("ожидался созданный RedisCache")
	}

	if cache.client == nil {
		t.Fatal("ожидался созданный Redis client")
	}

	if err := cache.Close(); err != nil {
		t.Fatalf("ошибка закрытия Redis: %v", err)
	}
}

func TestGetBaggageNotFound(t *testing.T) {
	cache := NewRedisCache("localhost:6379", "", 0)
	defer cache.Close()

	id := uint64(time.Now().UnixNano())

	info, err := cache.GetBaggage(context.Background(), id)

	if err != nil {
		t.Fatalf("не ожидалась ошибка: %v", err)
	}
	if info != nil {
		t.Fatalf("ожидался nil, получено: %+v", info)
	}
}

func TestSetAndGetBaggage(t *testing.T) {
	cache := NewRedisCache("localhost:6379", "", 0)
	defer cache.Close()

	ctx := context.Background()
	id := uint64(time.Now().UnixNano())

	expected := &models.BaggageInfo{
		ID:              id,
		OwnerName:       "Test Passenger",
		FlightNumber:    "SU123",
		Status:          "scanning",
		CurrentLocation: "Terminal A",
	}

	if err := cache.SetBaggage(ctx, expected); err != nil {
		t.Fatalf("ошибка сохранения: %v", err)
	}
	defer cache.DeleteBaggage(ctx, id)

	actual, err := cache.GetBaggage(ctx, id)
	if err != nil {
		t.Fatalf("ошибка получения: %v", err)
	}
	if actual == nil {
		t.Fatal("ожидались данные багажа")
	}
	if *actual != *expected {
		t.Errorf("данные не совпадают: ожидалось %+v, получено %+v", expected, actual)
	}
}

func TestDeleteBaggage(t *testing.T) {
	cache := NewRedisCache("localhost:6379", "", 0)
	defer cache.Close()

	ctx := context.Background()
	id := uint64(time.Now().UnixNano())

	info := &models.BaggageInfo{
		ID:              id,
		OwnerName:       "Test Passenger",
		FlightNumber:    "SU123",
		Status:          "loaded",
		CurrentLocation: "Aircraft",
	}

	if err := cache.SetBaggage(ctx, info); err != nil {
		t.Fatalf("ошибка подготовки данных: %v", err)
	}

	if err := cache.DeleteBaggage(ctx, id); err != nil {
		t.Fatalf("ошибка удаления: %v", err)
	}

	actual, err := cache.GetBaggage(ctx, id)
	if err != nil {
		t.Fatalf("ошибка проверки удаления: %v", err)
	}
	if actual != nil {
		t.Errorf("ожидался nil после удаления, получено: %+v", actual)
	}
}

func TestGetBaggageInvalidJSON(t *testing.T) {
	cache := NewRedisCache("localhost:6379", "", 0)
	defer cache.Close()

	ctx := context.Background()
	id := uint64(time.Now().UnixNano())
	key := fmt.Sprintf("baggage:%d", id)

	if err := cache.client.Set(ctx, key, "{invalid json", time.Minute).Err(); err != nil {
		t.Fatalf("ошибка подготовки данных: %v", err)
	}
	defer cache.client.Del(ctx, key)

	info, err := cache.GetBaggage(ctx, id)

	if err == nil {
		t.Fatal("ожидалась ошибка разбора JSON")
	}
	if info != nil {
		t.Errorf("ожидался nil, получено: %+v", info)
	}
}

func TestSetBaggageRedisError(t *testing.T) {
	cache := NewRedisCache("127.0.0.1:1", "", 0)
	defer cache.Close()

	info := &models.BaggageInfo{
		ID:              123,
		OwnerName:       "Test Passenger",
		FlightNumber:    "SU123",
		Status:          "loaded",
		CurrentLocation: "Aircraft",
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := cache.SetBaggage(ctx, info); err == nil {
		t.Fatal("ожидалась ошибка подключения к Redis")
	}
}

func TestGetBaggageRedisError(t *testing.T) {
	cache := NewRedisCache("127.0.0.1:1", "", 0)
	defer cache.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	info, err := cache.GetBaggage(ctx, 123)

	if err == nil {
		t.Fatal("ожидалась ошибка подключения к Redis")
	}
	if info != nil {
		t.Errorf("ожидался nil, получено: %+v", info)
	}
}

func TestDeleteBaggageRedisError(t *testing.T) {
	cache := NewRedisCache("127.0.0.1:1", "", 0)
	defer cache.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := cache.DeleteBaggage(ctx, 123); err == nil {
		t.Fatal("ожидалась ошибка подключения к Redis")
	}
}
