package scanner_api

import (
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestScanBaggageRequestGeneratedMethods(t *testing.T) {
	original := &ScanBaggageRequest{
		BaggageId:       456,
		Status:          "arrived",
		CurrentLocation: "Unloading №1",
	}

	original.ProtoMessage()

	if original.String() == "" {
		t.Fatal("String() вернул пустую строку")
	}
	if original.GetBaggageId() != 456 {
		t.Fatal("неверный BaggageId")
	}
	if original.GetStatus() != "arrived" {
		t.Fatal("неверный Status")
	}
	if original.GetCurrentLocation() != "Unloading №1" {
		t.Fatal("неверный CurrentLocation")
	}

	if original.ProtoReflect().Descriptor().Name() != "ScanBaggageRequest" {
		t.Fatal("неверный descriptor")
	}

	descriptor, indexes := original.Descriptor()
	if len(descriptor) == 0 || len(indexes) == 0 {
		t.Fatal("Descriptor() вернул пустые данные")
	}

	data, err := proto.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	decoded := &ScanBaggageRequest{}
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

func TestScanBaggageRequestNilGetters(t *testing.T) {
	var request *ScanBaggageRequest

	if request.GetBaggageId() != 0 ||
		request.GetStatus() != "" ||
		request.GetCurrentLocation() != "" {
		t.Fatal("неверные nil getters")
	}

	if request.ProtoReflect().Descriptor().Name() != "ScanBaggageRequest" {
		t.Fatal("неверный descriptor nil-сообщения")
	}
}

func TestScanBaggageResponseGeneratedMethods(t *testing.T) {
	original := &ScanBaggageResponse{}

	original.ProtoMessage()
	_ = original.String()

	if original.ProtoReflect().Descriptor().Name() != "ScanBaggageResponse" {
		t.Fatal("неверный descriptor")
	}

	descriptor, indexes := original.Descriptor()
	if len(descriptor) == 0 || len(indexes) == 0 {
		t.Fatal("Descriptor() вернул пустые данные")
	}

	data, err := proto.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	decoded := &ScanBaggageResponse{}
	if err := proto.Unmarshal(data, decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !proto.Equal(original, decoded) {
		t.Fatal("сообщения отличаются после сериализации")
	}

	original.Reset()
	if !proto.Equal(original, &ScanBaggageResponse{}) {
		t.Fatal("Reset не очистил сообщение")
	}
}
