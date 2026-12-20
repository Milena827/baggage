package pgstorage

import (
	"context"

	"baggage-service/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
)

func (s *PGstorage) RegisterBaggage(
	ctx context.Context,
	info *models.BaggageInfo,
) (uint64, error) {
	query := s.addQuery(info)

	queryText, args, err := query.ToSql()
	if err != nil {
		return 0, errors.Wrap(err, "generate query error")
	}

	var id uint64
	err = s.db.QueryRow(ctx, queryText, args...).Scan(&id)
	if err != nil {
		return 0, errors.Wrap(err, "execute query error")
	}

	return id, nil
}

func (s *PGstorage) addQuery(info *models.BaggageInfo) squirrel.Sqlizer {
	return squirrel.Insert(tableName).
		Columns(
			OwnerNameColumnName,
			FlightNumberColumnName,
			StatusColumnName,
			CurrentLocationColumnName,
		).
		Values(
			info.OwnerName,
			info.FlightNumber,
			info.Status,
			info.CurrentLocation,
		).
		PlaceholderFormat(squirrel.Dollar).
		Suffix("RETURNING " + IDColumnName)
}
