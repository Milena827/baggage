package pgstorage

import (
	"context"

	"baggage-service/internal/models"
	"github.com/pkg/errors"
)

func (s *PGstorage) GetBaggageByID(ctx context.Context, id uint64) (*models.BaggageInfo, error) {
	var info models.BaggageInfo
	query := `SELECT id, owner_name, flight_number, status, current_location FROM baggage WHERE id = $1`

	err := s.db.QueryRow(ctx, query, id).Scan(&info.ID, &info.OwnerName, &info.FlightNumber, &info.Status, &info.CurrentLocation)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка получения багажа")
	}
	return &info, nil
}
