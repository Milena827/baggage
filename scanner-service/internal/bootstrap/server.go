package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"scanner-service/config"
	scannerapiserver "scanner-service/internal/api/scanner_api_server"
	pb "scanner-service/internal/pb/scanner_api"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRun(ctx context.Context, api *scannerapiserver.Server, cfg *config.Config) error {
	if ctx == nil {
		return fmt.Errorf("контекст приложения не инициализирован")
	}

	if api == nil {
		return fmt.Errorf("Scanner API Server не инициализирован")
	}

	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("ошибка конфигурации Scanner Service: %w", err)
	}

	grpcListener, err := net.Listen("tcp", cfg.ScannerServiceSettings.GRPCAddr)
	if err != nil {
		return fmt.Errorf("не удалось запустить gRPC listener: %w", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterScannerServiceServer(grpcServer, api)

	grpcErrors := make(chan error, 1)

	go func() {
		slog.Info("scanner gRPC-server listening", "address", grpcListener.Addr().String())
		grpcErrors <- grpcServer.Serve(grpcListener)
	}()

	grpcConn, err := grpc.DialContext(
		ctx,
		grpcListener.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		grpcServer.Stop()
		return fmt.Errorf("не удалось подключиться к Scanner gRPC Server: %w", err)
	}
	defer grpcConn.Close()

	handler, err := newGatewayHandler(cfg, grpcConn)
	if err != nil {
		grpcServer.Stop()
		return fmt.Errorf("не удалось создать HTTP Gateway: %w", err)
	}

	httpListener, err := net.Listen("tcp", cfg.ScannerServiceSettings.HTTPAddr)
	if err != nil {
		grpcServer.Stop()
		return fmt.Errorf("не удалось запустить HTTP listener: %w", err)
	}

	httpServer := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	httpErrors := make(chan error, 1)

	go func() {
		slog.Info("scanner HTTP Gateway listening", "address", httpListener.Addr().String())
		httpErrors <- httpServer.Serve(httpListener)
	}()

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			slog.Error("ошибка остановки HTTP Gateway", "error", err)
			_ = httpServer.Close()
		}

		grpcStopped := make(chan struct{})

		go func() {
			grpcServer.GracefulStop()
			close(grpcStopped)
		}()

		select {
		case <-grpcStopped:
		case <-shutdownCtx.Done():
			slog.Warn("graceful shutdown gRPC не завершился вовремя")
			grpcServer.Stop()
		}

		slog.Info("Scanner Service stopped")
	}()

	select {
	case <-ctx.Done():
		slog.Info("получен сигнал остановки Scanner Service")
		return nil

	case err := <-grpcErrors:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			return fmt.Errorf("ошибка gRPC Server: %w", err)
		}

		return nil

	case err := <-httpErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("ошибка HTTP Gateway: %w", err)
		}

		return nil
	}
}

func newGatewayHandler(cfg *config.Config, grpcConn *grpc.ClientConn) (http.Handler, error) {
	if cfg == nil {
		return nil, fmt.Errorf("конфигурация не инициализирована")
	}

	if grpcConn == nil {
		return nil, fmt.Errorf("gRPC connection не инициализирован")
	}

	swaggerPath := os.Getenv("swaggerPath")
	if swaggerPath == "" {
		swaggerPath = "internal/pb/swagger/scanner_api/scanner.swagger.json"
	}

	router := chi.NewRouter()

	router.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})

	router.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux()

	if err := pb.RegisterScannerServiceHandler(
		context.Background(),
		mux,
		grpcConn,
	); err != nil {
		return nil, fmt.Errorf("ошибка регистрации gRPC Gateway: %w", err)
	}

	router.Mount("/", mux)

	return router, nil
}
