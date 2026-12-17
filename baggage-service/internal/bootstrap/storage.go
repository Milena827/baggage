package bootstrap

import (
	"fmt"

	"baggage-service/config"
	"baggage-service/internal/storage/cache/rediscache"
	"baggage-service/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGstorage {
	// Явно указываем 127.0.0.1 вместо localhost для избежания проблем с IPv6 на Windows
	host := cfg.Database.Host
	if host == "localhost" {
		host = "127.0.0.1"
	}

	connString := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		host, cfg.Database.Port, cfg.Database.Username, cfg.Database.Password, cfg.Database.DBName, cfg.Database.SSLMode)

	storage, err := pgstorage.NewPGStorge(connString)
	if err != nil {
		panic(fmt.Sprintf("ошибка инициализации бд: %v", err))
	}
	return storage
}

func InitRedisCache(cfg *config.Config) *rediscache.RedisCache {
	addr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
	return rediscache.NewRedisCache(addr, cfg.Redis.Password, cfg.Redis.DB)
}
