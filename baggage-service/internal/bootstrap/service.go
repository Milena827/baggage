package bootstrap

import (
	"context"

	"baggage-service/config"
	baggageService "baggage-service/internal/services/baggageService"
)

func InitBaggageService(
	storage baggageService.BaggageStorage,
	cache baggageService.BaggageCache,
	cfg *config.Config,
) *baggageService.BaggageService {
	return baggageService.NewBaggageService(
		context.Background(),
		storage,
		cache,
		cfg.BaggageServiceSettings.MinOwnerNameLen,
		cfg.BaggageServiceSettings.MaxOwnerNameLen,
		cfg.BaggageServiceSettings.MinFlightNumberLen,
		cfg.BaggageServiceSettings.MaxFlightNumberLen,
	)
}
