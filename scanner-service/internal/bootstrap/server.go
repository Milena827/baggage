package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	scannerapiserver "scanner-service/internal/api/scanner_api_server"
	pb "scanner-service/internal/pb/scanner_api"

	"scanner-service/config"
	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRun(api *scannerapiserver.Server, cfg *config.Config) {
	go func() {
		if err := runGRPCServer(api, cfg.ScannerServiceSettings.GRPCAddr); err != nil {
			panic(fmt.Errorf("failed to run gRPC server: %v", err))
		}
	}()

	if err := runGatewayServer(cfg); err != nil {
		panic(fmt.Errorf("failed to run gateway server: %v", err))
	}
}

func runGRPCServer(api *scannerapiserver.Server, addr string) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	pb.RegisterScannerServiceServer(s, api)

	slog.Info("scanner gRPC-server listening on " + addr)
	return s.Serve(lis)
}

func runGatewayServer(cfg *config.Config) error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	swaggerPath := os.Getenv("swaggerPath")
	if swaggerPath == "" {
		swaggerPath = "internal/pb/swagger/scanner_api/scanner.swagger.json"
	}

	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})

	r.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	grpcAddr := cfg.ScannerServiceSettings.GRPCAddr
	err := pb.RegisterScannerServiceHandlerFromEndpoint(ctx, mux, grpcAddr, opts)
	if err != nil {
		panic(err)
	}

	r.Mount("/", mux)

	slog.Info("scanner gRPC-Gateway listening on " + cfg.ScannerServiceSettings.HTTPAddr)
	return http.ListenAndServe(cfg.ScannerServiceSettings.HTTPAddr, r)
}
