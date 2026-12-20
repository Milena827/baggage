package scannerapiserver

import (
	"context"

	"scanner-service/internal/models"
	pb "scanner-service/internal/pb/scanner_api"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type scanEventProducer interface {
	SendScanEvent(ctx context.Context, event *models.ScanEvent) error
}

type Server struct {
	pb.UnimplementedScannerServiceServer
	producer scanEventProducer
}

func NewServer(p scanEventProducer) *Server {
	return &Server{producer: p}
}

func (s *Server) ScanBaggage(ctx context.Context, req *pb.ScanBaggageRequest) (*pb.ScanBaggageResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "запрос на сканирование не может быть пустым")
	}

	if s == nil || s.producer == nil {
		return nil, status.Error(codes.FailedPrecondition, "Kafka producer не инициализирован")
	}

	event := &models.ScanEvent{
		BaggageID:       req.BaggageId,
		Status:          req.Status,
		CurrentLocation: req.CurrentLocation,
	}

	if err := s.producer.SendScanEvent(ctx, event); err != nil {
		return nil, status.Error(codes.Unavailable, "не удалось отправить событие сканирования в Kafka")
	}

	return &pb.ScanBaggageResponse{}, nil
}
