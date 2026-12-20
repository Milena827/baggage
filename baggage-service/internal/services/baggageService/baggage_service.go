package baggageService

import (
	"context"

	"baggage-service/internal/models"
)

type BaggageStorage interface {
	RegisterBaggage(ctx context.Context, info *models.BaggageInfo) (uint64, error)
	GetBaggageByID(ctx context.Context, id uint64) (*models.BaggageInfo, error)
	UpdateBaggageStatus(ctx context.Context, id uint64, status, location string) error
}

type BaggageCache interface {
	GetBaggage(ctx context.Context, id uint64) (*models.BaggageInfo, error)
	SetBaggage(ctx context.Context, info *models.BaggageInfo) error
	DeleteBaggage(ctx context.Context, id uint64) error
}

type BaggageService struct {
	baggageStorage  BaggageStorage
	baggageCache    BaggageCache
	minOwnerNameLen int
	maxOwnerNameLen int
	minFlightLen    int
	maxFlightLen    int
}

func NewBaggageService(
	ctx context.Context,
	baggageStorage BaggageStorage,
	baggageCache BaggageCache,
	minOwnerNameLen, maxOwnerNameLen, minFlightLen, maxFlightLen int,
) *BaggageService {
	return &BaggageService{
		baggageStorage:  baggageStorage,
		baggageCache:    baggageCache,
		minOwnerNameLen: minOwnerNameLen,
		maxOwnerNameLen: maxOwnerNameLen,
		minFlightLen:    minFlightLen,
		maxFlightLen:    maxFlightLen,
	}
}
