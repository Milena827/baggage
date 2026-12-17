package baggageService

import (
	"context"

	"baggage-service/internal/models"
)

type BaggageStorage interface {
	RegisterBaggage(ctx context.Context, info *models.BaggageInfo) (uint64, error)
	GetBaggageByID(ctx context.Context, id uint64) (*models.BaggageInfo, error)
	UpdateBaggageStatus(ctx context.Context, id uint64, status, location string) error // <-- ДОБАВИТЬ ЭТО
}

type BaggageCache interface {
	GetBaggage(ctx context.Context, id uint64) (*models.BaggageInfo, error)
	SetBaggage(ctx context.Context, info *models.BaggageInfo) error
	DeleteBaggage(ctx context.Context, id uint64) error
}

type BaggageService struct {
	storage   BaggageStorage
	cache     BaggageCache
	minName   int
	maxName   int
	minFlight int
	maxFlight int
}

func NewBaggageService(storage BaggageStorage, cache BaggageCache, minName, maxName, minFlight, maxFlight int) *BaggageService {
	return &BaggageService{
		storage:   storage,
		cache:     cache,
		minName:   minName,
		maxName:   maxName,
		minFlight: minFlight,
		maxFlight: maxFlight,
	}
}
