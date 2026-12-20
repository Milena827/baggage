package bootstrap

import (
	"fmt"
	"log"

	"baggage-service/config"
	"baggage-service/internal/storage/cache/rediscache"
	"baggage-service/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGstorage {
	host := cfg.Database.Host
	if host == "localhost" {
		host = "127.0.0.1"
	}

	connectionString := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		host,
		cfg.Database.Port,
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)

	storage, err := pgstorage.NewPGStorge(connectionString)
	if err != nil {
		log.Panic(fmt.Sprintf("ошибка инициализации БД, %v", err))
		panic(err)
	}

	return storage
}

func InitRedisCache(cfg *config.Config) *rediscache.RedisCache {
	connectionString := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)

	return rediscache.NewRedisCache(
		connectionString,
		cfg.Redis.Password,
		cfg.Redis.DB,
	)
}
