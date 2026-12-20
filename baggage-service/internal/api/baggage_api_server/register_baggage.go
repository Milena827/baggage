package baggageapiserver

import (
	"context"
	stderrors "errors"

	"baggage-service/internal/models"
	pb "baggage-service/internal/pb/baggage_api"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *BaggageAPI) RegisterBaggage(
	ctx context.Context,
	req *pb.RegisterBaggageRequest,
) (*pb.RegisterBaggageResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "некорректные входные данные")
	}

	id, err := s.baggageService.RegisterBaggage(ctx, req.OwnerName, req.FlightNumber)
	if err != nil {
		if stderrors.Is(err, models.ErrInvalidArgument) {
			return nil, status.Error(codes.InvalidArgument, "некорректные входные данные")
		}
		return nil, err
	}

	return &pb.RegisterBaggageResponse{Id: id}, nil
}
