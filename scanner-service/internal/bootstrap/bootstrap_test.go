package bootstrap

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scanner-service/config"
	scannerapiserver "scanner-service/internal/api/scanner_api_server"
	"scanner-service/internal/producer"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestNewGatewayHandlerNilConfig(t *testing.T) {
	handler, err := newGatewayHandler(nil, nil)

	if err == nil {
		t.Fatal("ожидалась ошибка для nil-конфигурации")
	}

	if handler != nil {
		t.Fatal("ожидался nil-handler")
	}
}

func TestNewGatewayHandlerNilGRPCConnection(t *testing.T) {
	cfg := &config.Config{}

	handler, err := newGatewayHandler(cfg, nil)

	if err == nil {
		t.Fatal("ожидалась ошибка для nil gRPC connection")
	}

	if handler != nil {
		t.Fatal("ожидался nil-handler")
	}
}

func TestNewGatewayHandlerSwagger(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	go func() {
		_ = grpcServer.Serve(listener)
	}()
	defer grpcServer.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()

	conn, err := grpc.DialContext(
		ctx,
		listener.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	swaggerFile := filepath.Join(t.TempDir(), "scanner.swagger.json")
	swaggerContent := `{"swagger":"2.0","info":{"title":"Scanner Test"}}`

	if err := os.WriteFile(swaggerFile, []byte(swaggerContent), 0600); err != nil {
		t.Fatal(err)
	}

	oldPath := os.Getenv("swaggerPath")
	if err := os.Setenv("swaggerPath", swaggerFile); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if oldPath == "" {
			_ = os.Unsetenv("swaggerPath")
		} else {
			_ = os.Setenv("swaggerPath", oldPath)
		}
	}()

	handler, err := newGatewayHandler(&config.Config{}, conn)
	if err != nil {
		t.Fatalf("не удалось создать Gateway: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/swagger.json", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался HTTP 200, получен %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "Scanner Test") {
		t.Errorf("ответ не содержит ожидаемую Swagger-документацию: %s", rec.Body.String())
	}
}

func TestInitScannerAPI(t *testing.T) {
	var scannerProducer *producer.Producer

	api := InitScannerAPI(scannerProducer)

	if api == nil {
		t.Fatal("ожидался созданный Scanner API Server")
	}
}

func TestAppRunNilContext(t *testing.T) {
	err := AppRun(nil, nil, nil)

	if err == nil || !strings.Contains(err.Error(), "контекст приложения не инициализирован") {
		t.Fatalf("ожидалась ошибка nil-контекста, получено: %v", err)
	}
}

func TestAppRunNilAPI(t *testing.T) {
	err := AppRun(context.Background(), nil, nil)

	if err == nil || !strings.Contains(err.Error(), "Scanner API Server не инициализирован") {
		t.Fatalf("ожидалась ошибка nil API, получено: %v", err)
	}
}

func TestAppRunInvalidConfig(t *testing.T) {
	api := scannerapiserver.NewServer(nil)

	err := AppRun(context.Background(), api, &config.Config{})

	if err == nil || !strings.Contains(err.Error(), "ошибка конфигурации") {
		t.Fatalf("ожидалась ошибка конфигурации, получено: %v", err)
	}
}

func TestAppRunStartsAndStopsServers(t *testing.T) {
	swaggerFile := filepath.Join(t.TempDir(), "scanner.swagger.json")
	swaggerContent := `{"swagger":"2.0","info":{"title":"Scanner Test"}}`

	if err := os.WriteFile(swaggerFile, []byte(swaggerContent), 0600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("swaggerPath", swaggerFile)
	grpcProbe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	grpcAddr := grpcProbe.Addr().String()
	_ = grpcProbe.Close()

	httpProbe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	httpAddr := httpProbe.Addr().String()
	_ = httpProbe.Close()

	cfg := &config.Config{
		Kafka: config.KafkaConfig{
			Host:                 "localhost",
			Port:                 9092,
			BaggageScanTopicName: "baggage_scan_events",
		},
		ScannerServiceSettings: config.ScannerServiceSettings{
			HTTPAddr: httpAddr,
			GRPCAddr: grpcAddr,
		},
	}

	api := scannerapiserver.NewServer(nil)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- AppRun(ctx, api, cfg)
	}()

	httpURL := "http://" + httpAddr + "/swagger.json"
	connected := false

	for i := 0; i < 100; i++ {
		select {
		case err := <-done:
			t.Fatalf("AppRun завершился до проверки HTTP: %v", err)
		default:
		}

		resp, requestErr := http.Get(httpURL)
		if requestErr == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				connected = true
				break
			}
		}

		time.Sleep(20 * time.Millisecond)
	}

	if !connected {
		cancel()
		t.Fatal("HTTP Gateway не стал доступен")
	}

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("не ожидалась ошибка при штатной остановке: %v", err)
		}
	case <-time.After(7 * time.Second):
		t.Fatal("AppRun не завершился после отмены контекста")
	}
}
func TestAppRunGRPCPortAlreadyInUse(t *testing.T) {
    listener, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil {
        t.Fatal(err)
    }
    defer listener.Close()

    cfg := &config.Config{
        Kafka: config.KafkaConfig{
            Host:                 "localhost",
            Port:                 9092,
            BaggageScanTopicName: "baggage_scan_events",
        },
        ScannerServiceSettings: config.ScannerServiceSettings{
            HTTPAddr: "127.0.0.1:0",
            GRPCAddr: listener.Addr().String(),
        },
    }

    api := scannerapiserver.NewServer(nil)

    err = AppRun(context.Background(), api, cfg)
    if err == nil {
        t.Fatal("ожидалась ошибка занятого gRPC-порта")
    }

    if !strings.Contains(err.Error(), "не удалось запустить gRPC listener") {
        t.Fatalf("неожиданная ошибка: %v", err)
    }
}
func TestAppRunHTTPPortAlreadyInUse(t *testing.T) {
    httpListener, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil {
        t.Fatal(err)
    }
    defer httpListener.Close()

    grpcProbe, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil {
        t.Fatal(err)
    }
    grpcAddr := grpcProbe.Addr().String()
    _ = grpcProbe.Close()

    cfg := &config.Config{
        Kafka: config.KafkaConfig{
            Host:                 "localhost",
            Port:                 9092,
            BaggageScanTopicName: "baggage_scan_events",
        },
        ScannerServiceSettings: config.ScannerServiceSettings{
            HTTPAddr: httpListener.Addr().String(),
            GRPCAddr: grpcAddr,
        },
    }

    api := scannerapiserver.NewServer(nil)

    err = AppRun(context.Background(), api, cfg)
    if err == nil {
        t.Fatal("ожидалась ошибка занятого HTTP-порта")
    }

    if !strings.Contains(err.Error(), "не удалось запустить HTTP listener") {
        t.Fatalf("неожиданная ошибка: %v", err)
    }
}
