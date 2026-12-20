package models

import (
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestBaggageInfoModelGeneratedMethods(t *testing.T) {
	original := &BaggageInfoModel{
		Id:              123,
		OwnerName:       "Иван Иванов",
		FlightNumber:    "SU123",
		Status:          "В пути",
		CurrentLocation: "Сортировочный центр",
	}

	original.ProtoMessage()

	if original.GetId() != 123 {
		t.Errorf("GetId() = %d, ожидалось 123", original.GetId())
	}
	if original.GetOwnerName() != "Иван Иванов" {
		t.Errorf("неверный OwnerName: %s", original.GetOwnerName())
	}
	if original.GetFlightNumber() != "SU123" {
		t.Errorf("неверный FlightNumber: %s", original.GetFlightNumber())
	}
	if original.GetStatus() != "В пути" {
		t.Errorf("неверный Status: %s", original.GetStatus())
	}
	if original.GetCurrentLocation() != "Сортировочный центр" {
		t.Errorf("неверный CurrentLocation: %s", original.GetCurrentLocation())
	}

	if original.String() == "" {
		t.Error("String() вернул пустую строку")
	}

	if original.ProtoReflect().Descriptor() == nil {
		t.Error("ProtoReflect() не вернул дескриптор")
	}

	raw, path := original.Descriptor()
	if len(raw) == 0 || len(path) == 0 {
		t.Error("Descriptor() вернул пустые данные")
	}

	data, err := proto.Marshal(original)
	if err != nil {
		t.Fatalf("ошибка сериализации: %v", err)
	}

	decoded := &BaggageInfoModel{}
	if err := proto.Unmarshal(data, decoded); err != nil {
		t.Fatalf("ошибка десериализации: %v", err)
	}

	if !proto.Equal(original, decoded) {
		t.Errorf("после сериализации данные отличаются: %+v", decoded)
	}

	original.Reset()

	if !proto.Equal(original, &BaggageInfoModel{}) {
		t.Error("Reset() не сбросил модель")
	}
}

func TestBaggageInfoModelNilGetters(t *testing.T) {
	var baggage *BaggageInfoModel

	if baggage.GetId() != 0 {
		t.Error("GetId() для nil должен вернуть 0")
	}
	if baggage.GetOwnerName() != "" {
		t.Error("GetOwnerName() для nil должен вернуть пустую строку")
	}
	if baggage.GetFlightNumber() != "" {
		t.Error("GetFlightNumber() для nil должен вернуть пустую строку")
	}
	if baggage.GetStatus() != "" {
		t.Error("GetStatus() для nil должен вернуть пустую строку")
	}
	if baggage.GetCurrentLocation() != "" {
		t.Error("GetCurrentLocation() для nil должен вернуть пустую строку")
	}
}
