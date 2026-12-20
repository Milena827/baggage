package bootstrap

import (
	baggageService "baggage-service/internal/services/baggageService"
	baggageprocessor "baggage-service/internal/services/processors/baggage_processor"
)

func InitBaggageProcessor(
	service *baggageService.BaggageService,
) *baggageprocessor.BaggageProcessor {
	return baggageprocessor.NewBaggageProcessor(service)
}
