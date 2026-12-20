package baggageService

import (
	"context"
	"log/slog"

	"baggage-service/internal/models"

	"github.com/pkg/errors"
)

func (s *BaggageService) GetBaggageByID(ctx context.Context, id uint64) (*models.BaggageInfo, error) {
	if s.baggageCache != nil {
		cached, err := s.baggageCache.GetBaggage(ctx, id)
		if err == nil && cached != nil {
			return cached, nil
		}
		if err != nil {
			slog.Warn("ошибка чтения кэша, идем в БД", "error", err)
		}
	}

	info, err := s.baggageStorage.GetBaggageByID(ctx, id)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка получения из бд")
	}

	if s.baggageCache != nil {
		if err := s.baggageCache.SetBaggage(ctx, info); err != nil {
			slog.Warn("не удалось сохранить в кэш", "error", err)
		}
	}

	return info, nil
}
