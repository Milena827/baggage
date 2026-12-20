package baggageapiserver

import (
	"context"
	stderrors "errors"

	"baggage-service/internal/models"
	pb "baggage-service/internal/pb/baggage_api"
	modelspb "baggage-service/internal/pb/models"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *BaggageAPI) GetBaggageByID(
	ctx context.Context,
	req *pb.GetBaggageByIDRequest,
) (*pb.GetBaggageByIDResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "некорректные входные данные")
	}

	info, err := s.baggageService.GetBaggageByID(ctx, req.Id)
	if err != nil {
		if stderrors.Is(err, models.ErrBaggageNotFound) {
			return nil, status.Error(codes.NotFound, "багаж не найден")
		}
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
