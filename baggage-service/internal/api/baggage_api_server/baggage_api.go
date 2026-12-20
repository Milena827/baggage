package baggageapiserver

import (
	"context"

	"baggage-service/internal/models"
	pb "baggage-service/internal/pb/baggage_api"
)

type baggageService interface {
	RegisterBaggage(ctx context.Context, ownerName, flightNumber string) (uint64, error)
	GetBaggageByID(ctx context.Context, id uint64) (*models.BaggageInfo, error)
	UpdateBaggageStatus(ctx context.Context, id uint64, status, location string) error
}

type BaggageAPI struct {
	pb.UnimplementedBaggageServiceServer
	baggageService baggageService
}

func NewBaggageAPI(baggageService baggageService) *BaggageAPI {
	return &BaggageAPI{
		baggageService: baggageService,
	}
}
