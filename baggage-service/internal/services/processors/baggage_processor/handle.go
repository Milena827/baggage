package baggageprocessor

import (
	"context"

	"baggage-service/internal/models"
)

func (p *BaggageProcessor) Handle(
	ctx context.Context,
	event *models.ScanEvent,
) error {
	return p.baggageService.UpdateBaggageStatus(
		ctx,
		event.BaggageID,
		event.Status,
		event.CurrentLocation,
	)
}
