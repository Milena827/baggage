package baggageapiserver

import (
	"context"

	pb "baggage-service/internal/pb/baggage_api"
	modelspb "baggage-service/internal/pb/models"
	baggageService "baggage-service/internal/services/baggageService"
)

type Server struct {
	pb.UnimplementedBaggageServiceServer
	service *baggageService.BaggageService
}

func NewServer(service *baggageService.BaggageService) *Server {
	return &Server{service: service}
}

func (s *Server) RegisterBaggage(ctx context.Context, req *pb.RegisterBaggageRequest) (*pb.RegisterBaggageResponse, error) {
	id, err := s.service.RegisterBaggage(ctx, req.OwnerName, req.FlightNumber)
	if err != nil {
		return nil, err
	}
	return &pb.RegisterBaggageResponse{Id: id}, nil
}

func (s *Server) GetBaggageByID(ctx context.Context, req *pb.GetBaggageByIDRequest) (*pb.GetBaggageByIDResponse, error) {
	info, err := s.service.GetBaggageByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	model := &modelspb.BaggageInfoModel{
		Id:              info.ID,
		OwnerName:       info.OwnerName,
		FlightNumber:    info.FlightNumber,
		Status:          info.Status,
		CurrentLocation: info.CurrentLocation,
	}

	return &pb.GetBaggageByIDResponse{Baggage: model}, nil
}

func (s *Server) UpdateBaggageStatus(ctx context.Context, req *pb.UpdateBaggageStatusRequest) (*pb.UpdateBaggageStatusResponse, error) {
	// Заглушка, реализуем позже через Kafka consumer
	return &pb.UpdateBaggageStatusResponse{}, nil
}
