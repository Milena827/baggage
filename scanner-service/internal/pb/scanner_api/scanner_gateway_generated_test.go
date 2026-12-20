package scanner_api

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type gatewayTestServer struct {
	UnimplementedScannerServiceServer
	called  bool
	request *ScanBaggageRequest
}

func (s *gatewayTestServer) ScanBaggage(ctx context.Context, req *ScanBaggageRequest) (*ScanBaggageResponse, error) {
	s.called = true
	s.request = req
	return &ScanBaggageResponse{}, nil
}

type gatewayTestClient struct {
	called  bool
	request *ScanBaggageRequest
}

func (c *gatewayTestClient) ScanBaggage(ctx context.Context, req *ScanBaggageRequest, opts ...grpc.CallOption) (*ScanBaggageResponse, error) {
	c.called = true
	c.request = req
	return &ScanBaggageResponse{}, nil
}

func TestScannerGatewayHandlerServer(t *testing.T) {
	server := &gatewayTestServer{}
	mux := runtime.NewServeMux()

	if err := RegisterScannerServiceHandlerServer(context.Background(), mux, server); err != nil {
		t.Fatalf("регистрация Gateway: %v", err)
	}

	body := `{"baggageId":"123","status":"loaded","currentLocation":"Loading №2"}`
	req := httptest.NewRequest(http.MethodPost, "/scan", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался HTTP 200, получено %d: %s", rec.Code, rec.Body.String())
	}
	if !server.called {
		t.Fatal("локальный сервер не был вызван")
	}
	if server.request.GetBaggageId() != 123 {
		t.Fatalf("неверный BaggageId: %d", server.request.GetBaggageId())
	}
	if server.request.GetStatus() != "loaded" {
		t.Fatalf("неверный Status: %s", server.request.GetStatus())
	}
}

func TestScannerGatewayHandlerClient(t *testing.T) {
	client := &gatewayTestClient{}
	mux := runtime.NewServeMux()

	if err := RegisterScannerServiceHandlerClient(context.Background(), mux, client); err != nil {
		t.Fatalf("регистрация Gateway client: %v", err)
	}

	body := `{"baggageId":"456","status":"arrived","currentLocation":"Unloading №1"}`
	req := httptest.NewRequest(http.MethodPost, "/scan", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался HTTP 200, получено %d: %s", rec.Code, rec.Body.String())
	}
	if !client.called {
		t.Fatal("gRPC-клиент не был вызван")
	}
	if client.request.GetBaggageId() != 456 {
		t.Fatalf("неверный BaggageId: %d", client.request.GetBaggageId())
	}
}

func TestScannerGatewayInvalidJSON(t *testing.T) {
	server := &gatewayTestServer{}
	mux := runtime.NewServeMux()

	if err := RegisterScannerServiceHandlerServer(context.Background(), mux, server); err != nil {
		t.Fatalf("регистрация Gateway: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/scan", strings.NewReader("{invalid json"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ожидался HTTP 400, получено %d", rec.Code)
	}
	if server.called {
		t.Fatal("сервер не должен вызываться при некорректном JSON")
	}
}

func TestScannerGatewayEmptyBody(t *testing.T) {
	server := &gatewayTestServer{}
	mux := runtime.NewServeMux()

	if err := RegisterScannerServiceHandlerServer(context.Background(), mux, server); err != nil {
		t.Fatalf("регистрация Gateway: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/scan", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался HTTP 200, получено %d: %s", rec.Code, rec.Body.String())
	}
	if !server.called {
		t.Fatal("сервер должен вызываться для пустого тела")
	}
}

func TestScannerGatewayHandlerFromEndpoint(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("не удалось открыть порт: %v", err)
	}

	grpcServer := grpc.NewServer()
	RegisterScannerServiceServer(grpcServer, &gatewayTestServer{})

	go func() {
		_ = grpcServer.Serve(listener)
	}()
	defer grpcServer.Stop()

	mux := runtime.NewServeMux()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err = RegisterScannerServiceHandlerFromEndpoint(
		ctx,
		mux,
		listener.Addr().String(),
		[]grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())},
	)
	if err != nil {
		t.Fatalf("регистрация Gateway через endpoint: %v", err)
	}

	body := `{"baggageId":"789","status":"loaded","currentLocation":"Loading №2"}`
	req := httptest.NewRequest(http.MethodPost, "/scan", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался HTTP 200, получено %d: %s", rec.Code, rec.Body.String())
	}
}

func TestScannerGatewayHandlerWithGRPCConnection(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("не удалось открыть порт: %v", err)
	}

	grpcServer := grpc.NewServer()
	RegisterScannerServiceServer(grpcServer, &gatewayTestServer{})

	go func() {
		_ = grpcServer.Serve(listener)
	}()
	defer grpcServer.Stop()

	conn, err := grpc.NewClient(
		listener.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("создание gRPC-соединения: %v", err)
	}
	defer conn.Close()

	mux := runtime.NewServeMux()
	if err := RegisterScannerServiceHandler(context.Background(), mux, conn); err != nil {
		t.Fatalf("регистрация Gateway: %v", err)
	}

	body := `{"baggageId":"321","status":"arrived","currentLocation":"Check-in №1"}`
	req := httptest.NewRequest(http.MethodPost, "/scan", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался HTTP 200, получено %d: %s", rec.Code, rec.Body.String())
	}
}
