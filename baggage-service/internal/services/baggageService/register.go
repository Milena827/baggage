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

	id, err := s.storage.RegisterBaggage(ctx, info)
	if err != nil {
		return 0, errors.Wrap(err, "ошибка сохранения в бд")
	}

	info.ID = id
	return id, nil
}

func (s *BaggageService) validate(ownerName, flightNumber string) error {
	if len(ownerName) < s.minName || len(ownerName) > s.maxName {
		return errors.New("некорректная длина имени владельца")
	}
	if len(flightNumber) < s.minFlight || len(flightNumber) > s.maxFlight {
		return errors.New("некорректная длина номера рейса")
	}
	return nil
}
