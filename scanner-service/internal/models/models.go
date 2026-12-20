package models

type ScanEvent struct {
	BaggageID       uint64 `json:"baggage_id"`
	Status          string `json:"status"`
	CurrentLocation string `json:"current_location"`
}
