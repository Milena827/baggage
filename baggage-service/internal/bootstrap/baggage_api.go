package bootstrap

import (
	baggageapiserver "baggage-service/internal/api/baggage_api_server"
	baggageService "baggage-service/internal/services/baggageService"
)

func InitBaggageAPI(baggageService *baggageService.BaggageService) *baggageapiserver.BaggageAPI {
	return baggageapiserver.NewBaggageAPI(baggageService)
}
