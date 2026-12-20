package scanner_api

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type grpcTestServer struct {
	UnimplementedScannerServiceServer
	called  bool
	request *ScanBaggageRequest
}

func (s *grpcTestServer) ScanBaggage(ctx context.Context, req *ScanBaggageRequest) (*ScanBaggageResponse, error) {
	s.called = true
	s.request = req
	return &ScanBaggageResponse{}, nil
}

type grpcTestRegistrar struct {
	registered bool
	desc       *grpc.ServiceDesc
	impl       interface{}
}

func (r *grpcTestRegistrar) RegisterService(desc *grpc.ServiceDesc, impl interface{}) {
	r.registered = true
	r.desc = desc
	r.impl = impl
}

func TestScannerGRPCHandler(t *testing.T) {
	server := &grpcTestServer{}

	decode := func(target interface{}) error {
		req, ok := target.(*ScanBaggageRequest)
		if !ok {
			t.Fatal("неверный тип запроса")
		}
		req.BaggageId = 42
		req.Status = "loaded"
		req.CurrentLocation = "Loading №2"
		return nil
	}

	result, err := _ScannerService_ScanBaggage_Handler(
		server,
		context.Background(),
		decode,
		nil,
	)
	if err != nil {
		t.Fatalf("обработчик вернул ошибку: %v", err)
	}
	if _, ok := result.(*ScanBaggageResponse); !ok {
		t.Fatal("неверный тип ответа")
	}
	if !server.called || server.request.GetBaggageId() != 42 {
		t.Fatal("сервер не получил ожидаемый запрос")
	}
}

func TestScannerGRPCHandlerDecodeError(t *testing.T) {
	expected := errors.New("decode failed")

	_, err := _ScannerService_ScanBaggage_Handler(
		&grpcTestServer{},
		context.Background(),
		func(interface{}) error {
			return expected
		},
		nil,
	)

	if !errors.Is(err, expected) {
		t.Fatalf("ожидалась ошибка декодирования, получено: %v", err)
	}
}

func TestScannerGRPCHandlerInterceptor(t *testing.T) {
	server := &grpcTestServer{}
	interceptorCalled := false

	interceptor := func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		interceptorCalled = true

		if info.FullMethod != ScannerService_ScanBaggage_FullMethodName {
			t.Fatalf("неверный FullMethod: %s", info.FullMethod)
		}

		return handler(ctx, req)
	}

	result, err := _ScannerService_ScanBaggage_Handler(
		server,
		context.Background(),
		func(target interface{}) error {
			target.(*ScanBaggageRequest).BaggageId = 77
			return nil
		},
		interceptor,
	)

	if err != nil {
		t.Fatalf("обработчик вернул ошибку: %v", err)
	}
	if !interceptorCalled || !server.called {
		t.Fatal("interceptor или сервер не были вызваны")
	}
	if _, ok := result.(*ScanBaggageResponse); !ok {
		t.Fatal("неверный тип ответа")
	}
}

func TestUnimplementedScannerService(t *testing.T) {
	server := UnimplementedScannerServiceServer{}

	_, err := server.ScanBaggage(context.Background(), &ScanBaggageRequest{})
	if status.Code(err) != codes.Unimplemented {
		t.Fatalf("ожидался Unimplemented, получено: %v", err)
	}

	server.mustEmbedUnimplementedScannerServiceServer()
	server.testEmbeddedByValue()
}

func TestRegisterScannerServiceServer(t *testing.T) {
	registrar := &grpcTestRegistrar{}
	server := &grpcTestServer{}

	RegisterScannerServiceServer(registrar, server)

	if !registrar.registered {
		t.Fatal("сервис не зарегистрирован")
	}
	if registrar.desc != &ScannerService_ServiceDesc {
		t.Fatal("зарегистрирован неверный ServiceDesc")
	}
	if registrar.impl != server {
		t.Fatal("зарегистрирован неверный экземпляр сервера")
	}
}
