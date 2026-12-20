package baggageService

import (
	"context"
	"log/slog"

	"github.com/pkg/errors"
)

func (s *BaggageService) UpdateBaggageStatus(
	ctx context.Context,
	id uint64,
	status, location string,
) error {
	err := s.baggageStorage.UpdateBaggageStatus(ctx, id, status, location)
	if err != nil {
		return errors.Wrap(err, "ошибка обновления в бд")
	}

	if s.baggageCache != nil {
		if cacheErr := s.baggageCache.DeleteBaggage(ctx, id); cacheErr != nil {
			slog.Warn(
				"не удалось удалить багаж из кэша",
				"baggage_id", id,
				"error", cacheErr,
			)
		}
	}

	return nil
}
