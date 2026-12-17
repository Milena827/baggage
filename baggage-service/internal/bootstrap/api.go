package bootstrap

import (
	baggageapiserver "baggage-service/internal/api/baggage_api_server"
	baggageService "baggage-service/internal/services/baggageService"
)

func InitBaggageAPI(service *baggageService.BaggageService) *baggageapiserver.Server {
	return baggageapiserver.NewServer(service)
}
