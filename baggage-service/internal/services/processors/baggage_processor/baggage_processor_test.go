package baggageprocessor

import (
	"context"
	"errors"
	"testing"

	"baggage-service/internal/models"
)

type testProcessorService struct {
	id       uint64
	status   string
	location string
	err      error
	called   bool
}

func (s *testProcessorService) UpdateBaggageStatus(
	ctx context.Context,
	id uint64,
	status, location string,
) error {
	s.called = true
	s.id = id
	s.status = status
	s.location = location
	return s.err
}

func TestNewBaggageProcessor(t *testing.T) {
	service := &testProcessorService{}

	processor := NewBaggageProcessor(service)

	if processor == nil {
		t.Fatal("ожидался созданный BaggageProcessor")
	}

	if processor.baggageService == nil {
		t.Fatal("ожидался установленный baggageService")
	}
}

func TestHandleSuccess(t *testing.T) {
	service := &testProcessorService{}
	processor := NewBaggageProcessor(service)

	event := &models.ScanEvent{
		BaggageID:       42,
		Status:          "scanning",
		CurrentLocation: "Terminal A, Check-in 5",
	}

	err := processor.Handle(context.Background(), event)

	if err != nil {
		t.Fatalf("не ожидалась ошибка: %v", err)
	}

	if !service.called {
		t.Fatal("ожидался вызов UpdateBaggageStatus")
	}

	if service.id != 42 {
		t.Errorf("ожидался ID 42, получено: %d", service.id)
	}

	if service.status != "scanning" {
		t.Errorf("неверный статус: %q", service.status)
	}

	if service.location != "Terminal A, Check-in 5" {
		t.Errorf("неверное местоположение: %q", service.location)
	}
}

func TestHandleServiceError(t *testing.T) {
	expectedErr := errors.New("database unavailable")
	service := &testProcessorService{
		err: expectedErr,
	}
	processor := NewBaggageProcessor(service)

	event := &models.ScanEvent{
		BaggageID:       42,
		Status:          "loaded",
		CurrentLocation: "Aircraft",
	}

	err := processor.Handle(context.Background(), event)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("ожидалась исходная ошибка, получено: %v", err)
	}

	if !service.called {
		t.Fatal("ожидался вызов UpdateBaggageStatus")
	}
}
