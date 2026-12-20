package baggageService

import (
	"unicode/utf8"

	"baggage-service/internal/models"
)

func (s *BaggageService) validate(ownerName, flightNumber string) error {
	nameLength := utf8.RuneCountInString(ownerName)
	flightLength := utf8.RuneCountInString(flightNumber)

	if nameLength < s.minOwnerNameLen || nameLength > s.maxOwnerNameLen {
		return models.ErrInvalidArgument
	}

	if flightLength < s.minFlightLen || flightLength > s.maxFlightLen {
		return models.ErrInvalidArgument
	}

	return nil
}
