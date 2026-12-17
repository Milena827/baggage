package scannerapiserver

import (
	"context"

	"scanner-service/internal/models"
	pb "scanner-service/internal/pb/scanner_api"
	"scanner-service/internal/producer"
)

type Server struct {
	pb.UnimplementedScannerServiceServer
	producer *producer.Producer
}

func NewServer(p *producer.Producer) *Server {
	return &Server{producer: p}
}

func (s *Server) ScanBaggage(ctx context.Context, req *pb.ScanBaggageRequest) (*pb.ScanBaggageResponse, error) {
	event := &models.ScanEvent{
		BaggageID:       req.BaggageId,
		Status:          req.Status,
		CurrentLocation: req.CurrentLocation,
	}

	err := s.producer.SendScanEvent(ctx, event)
	if err != nil {
		return nil, err
	}

	return &pb.ScanBaggageResponse{}, nil
}
