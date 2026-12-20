package pgstorage

import (
	"context"

	"baggage-service/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
)

func (s *PGstorage) UpdateBaggageStatus(
	ctx context.Context,
	id uint64,
	status, location string,
) error {
	query := s.updateQuery(id, status, location)

	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}

	result, err := s.db.Exec(ctx, queryText, args...)
	if err != nil {
		return errors.Wrap(err, "execute query error")
	}

	if result.RowsAffected() == 0 {
		return models.ErrBaggageNotFound
	}

	return nil
}

func (s *PGstorage) updateQuery(
	id uint64,
	status, location string,
) squirrel.Sqlizer {
	return squirrel.Update(tableName).
		Set(StatusColumnName, status).
		Set(CurrentLocationColumnName, location).
		Set("updated_at", squirrel.Expr("NOW()")).
		Where(squirrel.Eq{IDColumnName: id}).
		PlaceholderFormat(squirrel.Dollar)
}
