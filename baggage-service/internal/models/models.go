package models

type BaggageInfo struct {
	ID              uint64
	OwnerName       string
	FlightNumber    string
	Status          string
	CurrentLocation string
}
