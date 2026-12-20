package baggageprocessor

import (
	"context"
)

type baggageService interface {
	UpdateBaggageStatus(
		ctx context.Context,
		id uint64,
		status, location string,
	) error
}

type BaggageProcessor struct {
	baggageService baggageService
}

func NewBaggageProcessor(baggageService baggageService) *BaggageProcessor {
	return &BaggageProcessor{
		baggageService: baggageService,
	}
}
