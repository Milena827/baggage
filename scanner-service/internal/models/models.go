package models

type ScanEvent struct {
	BaggageID       uint64
	Status          string
	CurrentLocation string
}
