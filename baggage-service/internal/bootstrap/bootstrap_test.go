package bootstrap

import (
	"net"
	"net/http"
	"io"
	"strings"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"baggage-service/config"
)

func TestInitBaggageService(t *testing.T) {
	cfg := &config.Config{
		BaggageServiceSettings: config.BaggageServiceSettings{
			MinOwnerNameLen:    2,
			MaxOwnerNameLen:    100,
			MinFlightNumberLen: 2,
			MaxFlightNumberLen: 20,
		},
	}

	service := InitBaggageService(nil, nil, cfg)

	if service == nil {
		t.Fatal("ожидался созданный BaggageService")
	}
}

func TestInitBaggageProcessor(t *testing.T) {
	processor := InitBaggageProcessor(nil)

	if processor == nil {
		t.Fatal("ожидался созданный BaggageProcessor")
	}
}

func TestInitBaggageAPI(t *testing.T) {
	api := InitBaggageAPI(nil)

	if api == nil {
		t.Fatal("ожидался созданный BaggageAPI")
	}
}

func TestInitBaggageConsumer(t *testing.T) {
	cfg := &config.Config{
		Kafka: config.KafkaConfig{
			Host:                 "localhost",
			Port:                 9092,
			BaggageScanTopicName: "baggage_scan_events",
		},
	}

	consumer := InitBaggageConsumer(cfg, nil)

	if consumer == nil {
		t.Fatal("ожидался созданный Kafka Consumer")
	}
}

func TestInitRedisCache(t *testing.T) {
	cfg := &config.Config{
		Redis: config.RedisConfig{
			Host: "localhost",
			Port: 6379,
			DB:   15,
		},
	}

	cache := InitRedisCache(cfg)

	if cache == nil {
		t.Fatal("ожидался созданный Redis Cache")
	}

	if err := cache.Close(); err != nil {
		t.Fatalf("ошибка закрытия Redis Cache: %v", err)
	}
}

func TestInitPGStorage(t *testing.T) {
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Host:     "localhost",
			Port:     5433,
			Username: "admin",
			Password: "admin",
			DBName:   "baggage_test_db",
			SSLMode:  "disable",
		},
	}

	storage := InitPGStorage(cfg)

	if storage == nil {
		t.Fatal("ожидался созданный PostgreSQL Storage")
	}

	storage.Close()
}

func TestInitPGStorageWithIPAddress(t *testing.T) {
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Host:     "127.0.0.1",
			Port:     5433,
			Username: "admin",
			Password: "admin",
			DBName:   "baggage_test_db",
			SSLMode:  "disable",
		},
	}

	storage := InitPGStorage(cfg)

	if storage == nil {
		t.Fatal("ожидался созданный PostgreSQL Storage")
	}

	storage.Close()
}

func TestRunGRPCServerPortAlreadyInUse(t *testing.T) {
	listener, err := net.Listen("tcp", ":50051")
	if err == nil {
		defer listener.Close()
	}

	err = runGRPCServer(nil)
	if err == nil {
		t.Fatal("ожидалась ошибка занятого gRPC-порта")
	}
}

func TestRunGatewayServerSwaggerFileNotFound(t *testing.T) {
	missingFile := filepath.Join(t.TempDir(), "missing.swagger.json")
	t.Setenv("swaggerPath", missingFile)

	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("ожидалась паника при отсутствии Swagger-файла")
		}
	}()

	_ = runGatewayServer()
}

func TestRunGRPCServerStartsSuccessfully(t *testing.T) {
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		t.Skipf("порт 50051 уже занят: %v", err)
	}
	listener.Close()

	serverStarted := make(chan struct{})

	go func() {
		api := InitBaggageAPI(nil)
		err := runGRPCServer(api)
		if err != nil {
			t.Errorf("ошибка запуска gRPC-сервера: %v", err)
		}
		close(serverStarted)
	}()

	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout(
			"tcp",
			"127.0.0.1:50051",
			100*time.Millisecond,
		)

		if err == nil {
			conn.Close()
			return
		}

		select {
		case <-serverStarted:
			t.Fatal("gRPC-сервер завершился до открытия порта")
		default:
		}

		time.Sleep(50 * time.Millisecond)
	}

	t.Fatal("gRPC-сервер не начал принимать подключения за 3 секунды")
}

func TestRunGatewayServerStartsSuccessfully(t *testing.T) {
	if os.Getenv("GATEWAY_HELPER_PROCESS") == "1" {
		_ = runGatewayServer()
		return
	}

	swaggerFile := filepath.Join(t.TempDir(), "swagger.json")
	if err := os.WriteFile(swaggerFile, []byte(`{"swagger":"2.0","info":{"title":"Test API","version":"1.0"}}`), 0600); err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		t.Skipf("порт 8080 уже занят: %v", err)
	}
	listener.Close()

	cmd := exec.Command(os.Args[0], "-test.run=^TestRunGatewayServerStartsSuccessfully$")
	cmd.Env = append(os.Environ(),
		"GATEWAY_HELPER_PROCESS=1",
		"swaggerPath="+swaggerFile,
	)

	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()

	deadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(deadline) {
		response, err := http.Get("http://127.0.0.1:8080/swagger.json")
		if err == nil {
    body, readErr := io.ReadAll(response.Body)
    response.Body.Close()

    if readErr != nil {
        t.Fatalf("ошибка чтения Swagger: %v", readErr)
    }

    if response.StatusCode != http.StatusOK {
        t.Fatalf("ожидался HTTP 200, получен %d", response.StatusCode)
    }

    if !strings.Contains(string(body), "Test API") {
        t.Fatalf("ответ не содержит Swagger-документацию: %s", body)
    }

    return
}

		time.Sleep(100 * time.Millisecond)
	}

	t.Fatal("Gateway не начал отвечать за 5 секунд")
}

func TestInitPGStorageError(t *testing.T) {
    cfg := &config.Config{
        Database: config.DatabaseConfig{
            Host:     "127.0.0.1",
            Port:     1,
            Username: "admin",
            Password: "admin",
            DBName:   "baggage_test_db",
            SSLMode:  "disable",
        },
    }

    defer func() {
        if recovered := recover(); recovered == nil {
            t.Fatal("ожидалась паника при ошибке подключения к PostgreSQL")
        }
    }()

    InitPGStorage(cfg)
}


func TestRunGatewayServerPortAlreadyInUse(t *testing.T) {
    swaggerFile := filepath.Join(t.TempDir(), "swagger.json")
    if err := os.WriteFile(swaggerFile, []byte(`{"swagger":"2.0","info":{"title":"Test API","version":"1.0"}}`), 0600); err != nil {
        t.Fatal(err)
    }

    listener, err := net.Listen("tcp", ":8080")
    if err != nil {
        t.Skipf("порт 8080 уже занят: %v", err)
    }
    defer listener.Close()

    t.Setenv("swaggerPath", swaggerFile)

    err = runGatewayServer()
    if err == nil {
        t.Fatal("ожидалась ошибка занятого HTTP-порта")
    }
}

func TestRunGatewayServerSwaggerEndpointFileNotFound(t *testing.T) {
    if os.Getenv("GATEWAY_ENDPOINT_HELPER") == "1" {
        _ = runGatewayServer()
        return
    }

    swaggerFile := filepath.Join(t.TempDir(), "swagger.json")
    if err := os.WriteFile(swaggerFile, []byte(`{"swagger":"2.0"}`), 0600); err != nil {
        t.Fatal(err)
    }

    listener, err := net.Listen("tcp", ":8080")
    if err != nil {
        t.Skipf("порт 8080 уже занят: %v", err)
    }
    listener.Close()

    t.Setenv("swaggerPath", swaggerFile)

    cmd := exec.Command(os.Args[0], "-test.run=^TestRunGatewayServerSwaggerEndpointFileNotFound$")
    cmd.Env = append(os.Environ(), "GATEWAY_ENDPOINT_HELPER=1")

    if err := cmd.Start(); err != nil {
        t.Fatal(err)
    }
    defer func() {
        _ = cmd.Process.Kill()
        _, _ = cmd.Process.Wait()
    }()

    deadline := time.Now().Add(5 * time.Second)

    for time.Now().Before(deadline) {
        response, requestErr := http.Get("http://127.0.0.1:8080/swagger.json")
        if requestErr == nil {
            response.Body.Close()

            if err := os.Remove(swaggerFile); err != nil {
                t.Fatal(err)
            }

            response, requestErr = http.Get("http://127.0.0.1:8080/swagger.json")
            if requestErr != nil {
                t.Fatalf("ошибка HTTP-запроса: %v", requestErr)
            }
            response.Body.Close()

            if response.StatusCode != http.StatusNotFound {
                t.Fatalf("ожидался HTTP 404, получен %d", response.StatusCode)
            }
            return
        }

        time.Sleep(50 * time.Millisecond)
    }

    t.Fatal("Gateway не стал доступен")
}
