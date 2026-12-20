package scanner_api

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc"
)

type fakeGRPCClientConn struct {
	method    string
	request   interface{}
	called    bool
	invokeErr error
}

func (f *fakeGRPCClientConn) Invoke(
	ctx context.Context,
	method string,
	args interface{},
	reply interface{},
	opts ...grpc.CallOption,
) error {
	f.called = true
	f.method = method
	f.request = args

	if f.invokeErr != nil {
		return f.invokeErr
	}

	response, ok := reply.(*ScanBaggageResponse)
	if !ok {
		return errors.New("неверный тип ответа")
	}

	*response = ScanBaggageResponse{}
	return nil
}

func (f *fakeGRPCClientConn) NewStream(
	context.Context,
	*grpc.StreamDesc,
	string,
	...grpc.CallOption,
) (grpc.ClientStream, error) {
	return nil, errors.New("потоки не поддерживаются тестовой заглушкой")
}

func TestScannerGRPCClientSuccess(t *testing.T) {
	connection := &fakeGRPCClientConn{}
	client := NewScannerServiceClient(connection)

	request := &ScanBaggageRequest{
		BaggageId:       123,
		Status:          "loaded",
		CurrentLocation: "Loading №2",
	}

	response, err := client.ScanBaggage(context.Background(), request)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if response == nil {
		t.Fatal("ответ не должен быть nil")
	}

	if !connection.called {
		t.Fatal("gRPC Invoke не был вызван")
	}

	if connection.method != ScannerService_ScanBaggage_FullMethodName {
		t.Fatalf("неверный метод: %s", connection.method)
	}

	received, ok := connection.request.(*ScanBaggageRequest)
	if !ok {
		t.Fatal("передан неверный тип запроса")
	}

	if received.GetBaggageId() != 123 {
		t.Fatalf("неверный BaggageId: %d", received.GetBaggageId())
	}
}

func TestScannerGRPCClientInvokeError(t *testing.T) {
	expected := errors.New("connection failed")
	connection := &fakeGRPCClientConn{invokeErr: expected}
	client := NewScannerServiceClient(connection)

	response, err := client.ScanBaggage(
		context.Background(),
		&ScanBaggageRequest{BaggageId: 456},
	)

	if !errors.Is(err, expected) {
		t.Fatalf("ожидалась ошибка %v, получено: %v", expected, err)
	}

	if response != nil {
		t.Fatal("при ошибке ответ должен быть nil")
	}

	if !connection.called {
		t.Fatal("gRPC Invoke не был вызван")
	}
}
