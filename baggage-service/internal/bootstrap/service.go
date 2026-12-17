package bootstrap

import (
	"baggage-service/config"
	"baggage-service/internal/services/baggageService"
	"baggage-service/internal/storage/cache/rediscache"
	"baggage-service/internal/storage/pgstorage"
)

func InitBaggageService(storage *pgstorage.PGstorage, cache *rediscache.RedisCache, cfg *config.Config) *baggageService.BaggageService {
	return baggageService.NewBaggageService(
		storage,
		cache,
		cfg.BaggageServiceSettings.MinOwnerNameLen,
		cfg.BaggageServiceSettings.MaxOwnerNameLen,
		cfg.BaggageServiceSettings.MinFlightNumberLen,
		cfg.BaggageServiceSettings.MaxFlightNumberLen,
	)
}
