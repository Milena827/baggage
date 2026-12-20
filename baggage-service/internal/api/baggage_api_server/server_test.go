package baggageapiserver

import (
	"context"
	"errors"
	"testing"

	"baggage-service/internal/models"
	pb "baggage-service/internal/pb/baggage_api"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type testBaggageService struct {
	registerID     uint64
	registerErr    error
	registerOwner  string
	registerFlight string

	baggageInfo *models.BaggageInfo
	getErr      error
	getID       uint64

	updateErr      error
	updateID       uint64
	updateStatus   string
	updateLocation string
}

func (s *testBaggageService) RegisterBaggage(
	ctx context.Context,
	ownerName, flightNumber string,
) (uint64, error) {
	s.registerOwner = ownerName
	s.registerFlight = flightNumber
	return s.registerID, s.registerErr
}

func (s *testBaggageService) GetBaggageByID(
	ctx context.Context,
	id uint64,
) (*models.BaggageInfo, error) {
	s.getID = id
	return s.baggageInfo, s.getErr
}

func (s *testBaggageService) UpdateBaggageStatus(
	ctx context.Context,
	id uint64,
	statusValue, location string,
) error {
	s.updateID = id
	s.updateStatus = statusValue
	s.updateLocation = location
	return s.updateErr
}

func TestNewBaggageAPI(t *testing.T) {
	service := &testBaggageService{}

	api := NewBaggageAPI(service)

	if api == nil {
		t.Fatal("ожидался созданный BaggageAPI")
	}

	if api.baggageService == nil {
		t.Fatal("ожидался установленный baggageService")
	}
}

func TestRegisterBaggageSuccess(t *testing.T) {
	service := &testBaggageService{
		registerID: 42,
	}
	api := NewBaggageAPI(service)

	resp, err := api.RegisterBaggage(context.Background(), &pb.RegisterBaggageRequest{
		OwnerName:    "Test Passenger",
		FlightNumber: "SU123",
	})

	if err != nil {
		t.Fatalf("не ожидалась ошибка: %v", err)
	}

	if resp == nil || resp.Id != 42 {
		t.Fatalf("ожидался ID 42, получено: %+v", resp)
	}

	if service.registerOwner != "Test Passenger" {
		t.Errorf("неверное имя владельца: %q", service.registerOwner)
	}

	if service.registerFlight != "SU123" {
		t.Errorf("неверный номер рейса: %q", service.registerFlight)
	}
}

func TestRegisterBaggageNilRequest(t *testing.T) {
	api := NewBaggageAPI(&testBaggageService{})

	resp, err := api.RegisterBaggage(context.Background(), nil)

	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("ожидался InvalidArgument, получено: %v", err)
	}

	if resp != nil {
		t.Fatalf("ожидался nil-response, получено: %+v", resp)
	}
}

func TestRegisterBaggageInvalidArgument(t *testing.T) {
	service := &testBaggageService{
		registerErr: models.ErrInvalidArgument,
	}
	api := NewBaggageAPI(service)

	resp, err := api.RegisterBaggage(context.Background(), &pb.RegisterBaggageRequest{
		OwnerName:    "",
		FlightNumber: "",
	})

	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("ожидался InvalidArgument, получено: %v", err)
	}

	if resp != nil {
		t.Fatalf("ожидался nil-response, получено: %+v", resp)
	}
}

func TestRegisterBaggageServiceError(t *testing.T) {
	expectedErr := errors.New("storage unavailable")
	service := &testBaggageService{
		registerErr: expectedErr,
	}
	api := NewBaggageAPI(service)

	resp, err := api.RegisterBaggage(context.Background(), &pb.RegisterBaggageRequest{
		OwnerName:    "Test Passenger",
		FlightNumber: "SU123",
	})

	if !errors.Is(err, expectedErr) {
		t.Fatalf("ожидалась исходная ошибка, получено: %v", err)
	}

	if resp != nil {
		t.Fatalf("ожидался nil-response, получено: %+v", resp)
	}
}

func TestGetBaggageByIDSuccess(t *testing.T) {
	service := &testBaggageService{
		baggageInfo: &models.BaggageInfo{
			ID:              42,
			OwnerName:       "Test Passenger",
			FlightNumber:    "SU123",
			Status:          "scanning",
			CurrentLocation: "Terminal A",
		},
	}
	api := NewBaggageAPI(service)

	resp, err := api.GetBaggageByID(context.Background(), &pb.GetBaggageByIDRequest{
		Id: 42,
	})

	if err != nil {
		t.Fatalf("не ожидалась ошибка: %v", err)
	}

	if resp == nil || resp.Baggage == nil {
		t.Fatal("ожидался ответ с информацией о багаже")
	}

	if resp.Baggage.Id != 42 ||
		resp.Baggage.OwnerName != "Test Passenger" ||
		resp.Baggage.FlightNumber != "SU123" ||
		resp.Baggage.Status != "scanning" ||
		resp.Baggage.CurrentLocation != "Terminal A" {
		t.Errorf("неверные данные багажа: %+v", resp.Baggage)
	}

	if service.getID != 42 {
		t.Errorf("ожидался ID 42, получено: %d", service.getID)
	}
}

func TestGetBaggageByIDNilRequest(t *testing.T) {
	api := NewBaggageAPI(&testBaggageService{})

	resp, err := api.GetBaggageByID(context.Background(), nil)

	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("ожидался InvalidArgument, получено: %v", err)
	}

	if resp != nil {
		t.Fatalf("ожидался nil-response, получено: %+v", resp)
	}
}

func TestGetBaggageByIDNotFound(t *testing.T) {
	service := &testBaggageService{
		getErr: models.ErrBaggageNotFound,
	}
	api := NewBaggageAPI(service)

	resp, err := api.GetBaggageByID(context.Background(), &pb.GetBaggageByIDRequest{
		Id: 999,
	})

	if status.Code(err) != codes.NotFound {
		t.Fatalf("ожидался NotFound, получено: %v", err)
	}

	if resp != nil {
		t.Fatalf("ожидался nil-response, получено: %+v", resp)
	}
}

func TestGetBaggageByIDServiceError(t *testing.T) {
	expectedErr := errors.New("database unavailable")
	service := &testBaggageService{
		getErr: expectedErr,
	}
	api := NewBaggageAPI(service)

	resp, err := api.GetBaggageByID(context.Background(), &pb.GetBaggageByIDRequest{
		Id: 42,
	})

	if !errors.Is(err, expectedErr) {
		t.Fatalf("ожидалась исходная ошибка, получено: %v", err)
	}

	if resp != nil {
		t.Fatalf("ожидался nil-response, получено: %+v", resp)
	}
}

func TestUpdateBaggageStatusSuccess(t *testing.T) {
	service := &testBaggageService{}
	api := NewBaggageAPI(service)

	resp, err := api.UpdateBaggageStatus(context.Background(), &pb.UpdateBaggageStatusRequest{
		Id:              42,
		Status:          "loaded",
		CurrentLocation: "Aircraft",
	})

	if err != nil {
		t.Fatalf("не ожидалась ошибка: %v", err)
	}

	if resp == nil {
		t.Fatal("ожидался созданный response")
	}

	if service.updateID != 42 ||
		service.updateStatus != "loaded" ||
		service.updateLocation != "Aircraft" {
		t.Errorf("неверные параметры обновления: %+v", service)
	}
}

func TestUpdateBaggageStatusNilRequest(t *testing.T) {
	api := NewBaggageAPI(&testBaggageService{})

	resp, err := api.UpdateBaggageStatus(context.Background(), nil)

	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("ожидался InvalidArgument, получено: %v", err)
	}

	if resp != nil {
		t.Fatalf("ожидался nil-response, получено: %+v", resp)
	}
}

func TestUpdateBaggageStatusServiceError(t *testing.T) {
	expectedErr := errors.New("update failed")
	service := &testBaggageService{
		updateErr: expectedErr,
	}
	api := NewBaggageAPI(service)

	resp, err := api.UpdateBaggageStatus(context.Background(), &pb.UpdateBaggageStatusRequest{
		Id:              42,
		Status:          "loaded",
		CurrentLocation: "Aircraft",
	})

	if !errors.Is(err, expectedErr) {
		t.Fatalf("ожидалась исходная ошибка, получено: %v", err)
	}

	if resp != nil {
		t.Fatalf("ожидался nil-response, получено: %+v", resp)
	}
}
