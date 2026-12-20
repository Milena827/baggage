package models

import (
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestScanEventModelGeneratedMethods(t *testing.T) {
	original := &ScanEventModel{
		BaggageId:       123,
		Status:          "loaded",
		CurrentLocation: "Loading №2",
	}

	original.ProtoMessage()

	if original.String() == "" {
		t.Fatal("String() вернул пустую строку")
	}

	if original.GetBaggageId() != 123 {
		t.Fatal("неверный BaggageId")
	}
	if original.GetStatus() != "loaded" {
		t.Fatal("неверный Status")
	}
	if original.GetCurrentLocation() != "Loading №2" {
		t.Fatal("неверный CurrentLocation")
	}

	if original.ProtoReflect().Descriptor().Name() != "ScanEventModel" {
		t.Fatal("неверный protobuf descriptor")
	}

	descriptor, indexes := original.Descriptor()
	if len(descriptor) == 0 || len(indexes) == 0 {
		t.Fatal("Descriptor() вернул пустые данные")
	}

	data, err := proto.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	decoded := &ScanEventModel{}
	if err := proto.Unmarshal(data, decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if !proto.Equal(original, decoded) {
		t.Fatal("сообщения отличаются после сериализации")
	}

	original.Reset()
	if original.GetBaggageId() != 0 ||
		original.GetStatus() != "" ||
		original.GetCurrentLocation() != "" {
		t.Fatal("Reset не очистил сообщение")
	}
}

func TestScanEventModelNilGetters(t *testing.T) {
	var event *ScanEventModel

	if event.GetBaggageId() != 0 {
		t.Fatal("неверный nil BaggageId")
	}
	if event.GetStatus() != "" {
		t.Fatal("неверный nil Status")
	}
	if event.GetCurrentLocation() != "" {
		t.Fatal("неверный nil CurrentLocation")
	}

	if event.ProtoReflect().Descriptor().Name() != "ScanEventModel" {
		t.Fatal("неверный descriptor nil-сообщения")
	}
}
