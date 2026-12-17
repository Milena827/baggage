package baggageService

import (
	"context"

	"github.com/pkg/errors"
)

func (s *BaggageService) UpdateBaggageStatus(ctx context.Context, id uint64, status, location string) error {
	err := s.storage.UpdateBaggageStatus(ctx, id, status, location)
	if err != nil {
		return errors.Wrap(err, "ошибка обновления в бд")
	}

	// Инвалидируем кэш
	if cacheErr := s.cache.DeleteBaggage(ctx, id); cacheErr != nil {
		// Логируем, но не прерываем выполнение
	}

	return nil
}
