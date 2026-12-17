package pgstorage

import (
	"context"

	"baggage-service/internal/models"
	"github.com/pkg/errors"
)

func (s *PGstorage) RegisterBaggage(ctx context.Context, info *models.BaggageInfo) (uint64, error) {
	var id uint64
	query := `INSERT INTO baggage (owner_name, flight_number, status, current_location) 
              VALUES ($1, $2, $3, $4) RETURNING id`

	err := s.db.QueryRow(ctx, query, info.OwnerName, info.FlightNumber, info.Status, info.CurrentLocation).Scan(&id)
	if err != nil {
		return 0, errors.Wrap(err, "ошибка регистрации багажа")
	}
	return id, nil
}
