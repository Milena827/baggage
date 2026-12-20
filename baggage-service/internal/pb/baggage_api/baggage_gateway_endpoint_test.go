package baggage_api

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestRegisterBaggageServiceHandlerFromEndpoint(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	server := grpc.NewServer()
	RegisterBaggageServiceServer(server, &gatewayTestServer{})

	go func() {
		_ = server.Serve(listener)
	}()
	defer server.Stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mux := runtime.NewServeMux()

	err = RegisterBaggageServiceHandlerFromEndpoint(
		ctx,
		mux,
		listener.Addr().String(),
		[]grpc.DialOption{
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		},
	)
	if err != nil {
		t.Fatalf("registration failed: %v", err)
	}

	if mux == nil {
		t.Fatal("expected initialized gateway mux")
	}
}

func TestRegisterBaggageServiceHandler(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	server := grpc.NewServer()
	RegisterBaggageServiceServer(server, &gatewayTestServer{})

	go func() {
		_ = server.Serve(listener)
	}()
	defer server.Stop()

	conn, err := grpc.NewClient(
		listener.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	mux := runtime.NewServeMux()

	if err := RegisterBaggageServiceHandler(
		context.Background(),
		mux,
		conn,
	); err != nil {
		t.Fatalf("registration failed: %v", err)
	}

	if mux == nil {
		t.Fatal("expected initialized gateway mux")
	}

	_ = time.Second
}
