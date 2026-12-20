package models

import "errors"

type BaggageInfo struct {
	ID              uint64
	OwnerName       string
	FlightNumber    string
	Status          string
	CurrentLocation string
}

type ScanEvent struct {
	BaggageID       uint64 `json:"baggage_id"`
	Status          string `json:"status"`
	CurrentLocation string `json:"current_location"`
}

var (
	ErrBaggageNotFound = errors.New("багаж не найден")
	ErrInvalidArgument = errors.New("некорректные входные данные")
)
