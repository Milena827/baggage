package baggageService

import (
	"context"

	"baggage-service/internal/models"

	"github.com/pkg/errors"
)

func (s *BaggageService) RegisterBaggage(ctx context.Context, ownerName, flightNumber string) (uint64, error) {
	if err := s.validate(ownerName, flightNumber); err != nil {
		return 0, err
	}

	info := &models.BaggageInfo{
		OwnerName:       ownerName,
		FlightNumber:    flightNumber,
		Status:          "registered",
		CurrentLocation: "Terminal A, Check-in",
	}

	id, err := s.baggageStorage.RegisterBaggage(ctx, info)
	if err != nil {
		return 0, errors.Wrap(err, "ошибка сохранения в бд")
	}

	info.ID = id
	return id, nil
}
