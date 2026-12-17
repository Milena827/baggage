package baggageService

import (
	"context"

	"baggage-service/internal/models"
	"github.com/pkg/errors"
)

func (s *BaggageService) GetBaggageByID(ctx context.Context, id uint64) (*models.BaggageInfo, error) {
	// 1. Пробуем взять из кэша
	cached, err := s.cache.GetBaggage(ctx, id)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка чтения кэша")
	}
	if cached != nil {
		return cached, nil
	}

	// 2. Если нет в кэше, берем из БД
	info, err := s.storage.GetBaggageByID(ctx, id)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка получения из бд")
	}

	// 3. Кладем в кэш для следующих запросов
	if err := s.cache.SetBaggage(ctx, info); err != nil {
		// Не критично, если кэш упал, просто логируем или игнорируем
	}

	return info, nil
}
