package baggageapiserver

import (
	"context"

	pb "baggage-service/internal/pb/baggage_api"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *BaggageAPI) UpdateBaggageStatus(
	ctx context.Context,
	req *pb.UpdateBaggageStatusRequest,
) (*pb.UpdateBaggageStatusResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "некорректные входные данные")
	}

	err := s.baggageService.UpdateBaggageStatus(
		ctx,
		req.Id,
		req.Status,
		req.CurrentLocation,
	)
	if err != nil {
		return nil, err
	}

	return &pb.UpdateBaggageStatusResponse{}, nil
}
