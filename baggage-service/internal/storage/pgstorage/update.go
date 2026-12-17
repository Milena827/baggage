package pgstorage

import (
	"context"

	"github.com/pkg/errors"
)

func (s *PGstorage) UpdateBaggageStatus(ctx context.Context, id uint64, status, location string) error {
	query := `UPDATE baggage SET status = $1, current_location = $2, updated_at = NOW() WHERE id = $3`

	result, err := s.db.Exec(ctx, query, status, location, id)
	if err != nil {
		return errors.Wrap(err, "ошибка обновления статуса багажа")
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("багаж с таким ID не найден")
	}

	return nil
}
