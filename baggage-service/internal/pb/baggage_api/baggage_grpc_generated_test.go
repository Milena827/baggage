package baggage_api

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type generatedTestServer struct {
	UnimplementedBaggageServiceServer
	called string
}

func (s *generatedTestServer) RegisterBaggage(
	ctx context.Context,
	req *RegisterBaggageRequest,
) (*RegisterBaggageResponse, error) {
	s.called = "RegisterBaggage"
	return &RegisterBaggageResponse{Id: 42}, nil
}

func (s *generatedTestServer) GetBaggageByID(
	ctx context.Context,
	req *GetBaggageByIDRequest,
) (*GetBaggageByIDResponse, error) {
	s.called = "GetBaggageByID"
	return &GetBaggageByIDResponse{}, nil
}

func (s *generatedTestServer) UpdateBaggageStatus(
	ctx context.Context,
	req *UpdateBaggageStatusRequest,
) (*UpdateBaggageStatusResponse, error) {
	s.called = "UpdateBaggageStatus"
	return &UpdateBaggageStatusResponse{}, nil
}

func TestGeneratedGRPCHandlers(t *testing.T) {
	server := &generatedTestServer{}
	ctx := context.Background()

	tests := []struct {
		name    string
		handler func() (interface{}, error)
		want    string
	}{
		{
			name: "RegisterBaggage",
			handler: func() (interface{}, error) {
				return _BaggageService_RegisterBaggage_Handler(
					server, ctx,
					func(v interface{}) error {
						*v.(*RegisterBaggageRequest) = RegisterBaggageRequest{
							OwnerName: "Test",
						}
						return nil
					},
					nil,
				)
			},
			want: "RegisterBaggage",
		},
		{
			name: "GetBaggageByID",
			handler: func() (interface{}, error) {
				return _BaggageService_GetBaggageByID_Handler(
					server, ctx,
					func(v interface{}) error {
						*v.(*GetBaggageByIDRequest) = GetBaggageByIDRequest{Id: 42}
						return nil
					},
					nil,
				)
			},
			want: "GetBaggageByID",
		},
		{
			name: "UpdateBaggageStatus",
			handler: func() (interface{}, error) {
				return _BaggageService_UpdateBaggageStatus_Handler(
					server, ctx,
					func(v interface{}) error {
						*v.(*UpdateBaggageStatusRequest) = UpdateBaggageStatusRequest{
							Id: 42,
						}
						return nil
					},
					nil,
				)
			},
			want: "UpdateBaggageStatus",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server.called = ""

			response, err := tt.handler()
			if err != nil {
				t.Fatalf("не ожидалась ошибка: %v", err)
			}
			if response == nil {
				t.Fatal("ожидался ответ")
			}
			if server.called != tt.want {
				t.Fatalf("ожидался вызов %s, получено %s", tt.want, server.called)
			}
		})
	}
}

func TestGeneratedGRPCHandlersDecodeError(t *testing.T) {
	expectedErr := errors.New("decode failed")
	server := &generatedTestServer{}
	ctx := context.Background()

	tests := []struct {
		name string
		call func() (interface{}, error)
	}{
		{
			name: "RegisterBaggage",
			call: func() (interface{}, error) {
				return _BaggageService_RegisterBaggage_Handler(
					server, ctx, func(interface{}) error { return expectedErr }, nil,
				)
			},
		},
		{
			name: "GetBaggageByID",
			call: func() (interface{}, error) {
				return _BaggageService_GetBaggageByID_Handler(
					server, ctx, func(interface{}) error { return expectedErr }, nil,
				)
			},
		},
		{
			name: "UpdateBaggageStatus",
			call: func() (interface{}, error) {
				return _BaggageService_UpdateBaggageStatus_Handler(
					server, ctx, func(interface{}) error { return expectedErr }, nil,
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := tt.call()
			if !errors.Is(err, expectedErr) {
				t.Fatalf("ожидалась ошибка декодирования, получено: %v", err)
			}
			if response != nil {
				t.Fatalf("ожидался nil response, получено: %+v", response)
			}
			if server.called != "" {
				t.Fatal("сервер не должен вызываться при ошибке декодирования")
			}
		})
	}
}

func TestGeneratedGRPCHandlersInterceptor(t *testing.T) {
	server := &generatedTestServer{}
	ctx := context.Background()

	tests := []struct {
		name       string
		fullMethod string
		call       func(grpc.UnaryServerInterceptor) (interface{}, error)
	}{
		{
			name:       "RegisterBaggage",
			fullMethod: BaggageService_RegisterBaggage_FullMethodName,
			call: func(i grpc.UnaryServerInterceptor) (interface{}, error) {
				return _BaggageService_RegisterBaggage_Handler(
					server, ctx, func(interface{}) error { return nil }, i,
				)
			},
		},
		{
			name:       "GetBaggageByID",
			fullMethod: BaggageService_GetBaggageByID_FullMethodName,
			call: func(i grpc.UnaryServerInterceptor) (interface{}, error) {
				return _BaggageService_GetBaggageByID_Handler(
					server, ctx, func(interface{}) error { return nil }, i,
				)
			},
		},
		{
			name:       "UpdateBaggageStatus",
			fullMethod: BaggageService_UpdateBaggageStatus_FullMethodName,
			call: func(i grpc.UnaryServerInterceptor) (interface{}, error) {
				return _BaggageService_UpdateBaggageStatus_Handler(
					server, ctx, func(interface{}) error { return nil }, i,
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server.called = ""
			interceptorCalled := false

			interceptor := func(
				ctx context.Context,
				req interface{},
				info *grpc.UnaryServerInfo,
				handler grpc.UnaryHandler,
			) (interface{}, error) {
				interceptorCalled = true
				if info.FullMethod != tt.fullMethod {
					t.Errorf("неверный FullMethod: %s", info.FullMethod)
				}
				if req == nil {
					t.Error("ожидался декодированный запрос")
				}
				return handler(ctx, req)
			}

			response, err := tt.call(interceptor)
			if err != nil {
				t.Fatalf("не ожидалась ошибка: %v", err)
			}
			if response == nil {
				t.Fatal("ожидался ответ")
			}
			if !interceptorCalled {
				t.Fatal("interceptor не был вызван")
			}
			if server.called != tt.name {
				t.Fatalf("ожидался вызов %s, получено %s", tt.name, server.called)
			}
		})
	}
}

func TestGeneratedUnimplementedServer(t *testing.T) {
	server := UnimplementedBaggageServiceServer{}
	ctx := context.Background()

	_, err := server.RegisterBaggage(ctx, &RegisterBaggageRequest{})
	if status.Code(err) != codes.Unimplemented {
		t.Errorf("RegisterBaggage: ожидался Unimplemented, получено %v", err)
	}

	_, err = server.GetBaggageByID(ctx, &GetBaggageByIDRequest{})
	if status.Code(err) != codes.Unimplemented {
		t.Errorf("GetBaggageByID: ожидался Unimplemented, получено %v", err)
	}

	_, err = server.UpdateBaggageStatus(ctx, &UpdateBaggageStatusRequest{})
	if status.Code(err) != codes.Unimplemented {
		t.Errorf("UpdateBaggageStatus: ожидался Unimplemented, получено %v", err)
	}

	server.mustEmbedUnimplementedBaggageServiceServer()
	server.testEmbeddedByValue()
}
