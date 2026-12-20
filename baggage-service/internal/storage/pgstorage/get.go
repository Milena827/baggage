package pgstorage

import (
	"context"

	"baggage-service/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
)

func (s *PGstorage) GetBaggageByID(
	ctx context.Context,
	id uint64,
) (*models.BaggageInfo, error) {
	query := s.getQuery(id)

	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}

	var info models.BaggageInfo

	err = s.db.QueryRow(ctx, queryText, args...).Scan(
		&info.ID,
		&info.OwnerName,
		&info.FlightNumber,
		&info.Status,
		&info.CurrentLocation,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrBaggageNotFound
		}
		return nil, errors.Wrap(err, "query error")
	}

	return &info, nil
}

func (s *PGstorage) getQuery(id uint64) squirrel.Sqlizer {
	return squirrel.Select(
		IDColumnName,
		OwnerNameColumnName,
		FlightNumberColumnName,
		StatusColumnName,
		CurrentLocationColumnName,
	).
		From(tableName).
		Where(squirrel.Eq{IDColumnName: id}).
		PlaceholderFormat(squirrel.Dollar)
}
