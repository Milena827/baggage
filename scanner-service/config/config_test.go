package config

import (
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestLoadConfigSuccess(t *testing.T) {
    dir := t.TempDir()
    filename := filepath.Join(dir, "config.yaml")

    content := `
kafka:
  host: localhost
  port: 9092
  baggageScanTopicName: baggage_scan_events
scannerServiceSettings:
  httpAddr: ":8082"
  grpcAddr: ":50052"
`

    if err := os.WriteFile(filename, []byte(content), 0600); err != nil {
        t.Fatalf("не удалось создать конфигурационный файл: %v", err)
    }

    cfg, err := LoadConfig(filename)
    if err != nil {
        t.Fatalf("не ожидалась ошибка загрузки: %v", err)
    }

    if cfg.Kafka.Host != "localhost" ||
        cfg.Kafka.Port != 9092 ||
        cfg.Kafka.BaggageScanTopicName != "baggage_scan_events" {
        t.Errorf("неверные настройки Kafka: %+v", cfg.Kafka)
    }

    if cfg.ScannerServiceSettings.HTTPAddr != ":8082" ||
        cfg.ScannerServiceSettings.GRPCAddr != ":50052" {
        t.Errorf("неверные настройки сервиса: %+v", cfg.ScannerServiceSettings)
    }
}

func TestLoadConfigEmptyFilename(t *testing.T) {
    _, err := LoadConfig("   ")

    if err == nil || !strings.Contains(err.Error(), "не указан путь") {
        t.Fatalf("ожидалась ошибка пустого пути, получено: %v", err)
    }
}

func TestLoadConfigFileNotFound(t *testing.T) {
    _, err := LoadConfig(filepath.Join(t.TempDir(), "missing.yaml"))

    if err == nil || !strings.Contains(err.Error(), "ошибка чтения файла") {
        t.Fatalf("ожидалась ошибка чтения файла, получено: %v", err)
    }
}

func TestLoadConfigInvalidYAML(t *testing.T) {
    filename := filepath.Join(t.TempDir(), "invalid.yaml")

    if err := os.WriteFile(filename, []byte("kafka: ["), 0600); err != nil {
        t.Fatal(err)
    }

    _, err := LoadConfig(filename)

    if err == nil || !strings.Contains(err.Error(), "ошибка парсинга YAML") {
        t.Fatalf("ожидалась ошибка парсинга YAML, получено: %v", err)
    }
}

func TestLoadConfigUnknownField(t *testing.T) {
    filename := filepath.Join(t.TempDir(), "unknown.yaml")

    content := `
kafka:
  host: localhost
  port: 9092
  baggageScanTopicName: baggage_scan_events
  unknownField: value
scannerServiceSettings:
  httpAddr: ":8082"
  grpcAddr: ":50052"
`

    if err := os.WriteFile(filename, []byte(content), 0600); err != nil {
        t.Fatal(err)
    }

    _, err := LoadConfig(filename)

    if err == nil {
        t.Fatal("ожидалась ошибка неизвестного поля")
    }
}

func TestLoadConfigValidationError(t *testing.T) {
    filename := filepath.Join(t.TempDir(), "invalid_config.yaml")

    content := `
kafka:
  host: localhost
  port: 9092
  baggageScanTopicName: ""
scannerServiceSettings:
  httpAddr: ":8082"
  grpcAddr: ":50052"
`

    if err := os.WriteFile(filename, []byte(content), 0600); err != nil {
        t.Fatal(err)
    }

    _, err := LoadConfig(filename)

    if err == nil || !strings.Contains(err.Error(), "не указано имя Kafka topic") {
        t.Fatalf("ожидалась ошибка проверки конфигурации, получено: %v", err)
    }
}

func TestValidateNilConfig(t *testing.T) {
    var cfg *Config

    err := cfg.Validate()

    if err == nil {
        t.Fatal("ожидалась ошибка для nil-конфигурации")
    }
}

func TestValidateInvalidFields(t *testing.T) {
    tests := []struct {
        name string
        cfg  Config
        want string
    }{
        {
            name: "empty Kafka host",
            cfg: Config{
                Kafka: KafkaConfig{Port: 9092, BaggageScanTopicName: "events"},
                ScannerServiceSettings: ScannerServiceSettings{
                    HTTPAddr: ":8082", GRPCAddr: ":50052",
                },
            },
            want: "не указан адрес Kafka",
        },
        {
            name: "zero Kafka port",
            cfg: Config{
                Kafka: KafkaConfig{Host: "localhost", Port: 0, BaggageScanTopicName: "events"},
                ScannerServiceSettings: ScannerServiceSettings{
                    HTTPAddr: ":8082", GRPCAddr: ":50052",
                },
            },
            want: "некорректный порт Kafka",
        },
        {
            name: "Kafka port above maximum",
            cfg: Config{
                Kafka: KafkaConfig{Host: "localhost", Port: 65536, BaggageScanTopicName: "events"},
                ScannerServiceSettings: ScannerServiceSettings{
                    HTTPAddr: ":8082", GRPCAddr: ":50052",
                },
            },
            want: "некорректный порт Kafka",
        },
        {
            name: "empty topic",
            cfg: Config{
                Kafka: KafkaConfig{Host: "localhost", Port: 9092},
                ScannerServiceSettings: ScannerServiceSettings{
                    HTTPAddr: ":8082", GRPCAddr: ":50052",
                },
            },
            want: "не указано имя Kafka topic",
        },
        {
            name: "empty HTTP address",
            cfg: Config{
                Kafka: KafkaConfig{Host: "localhost", Port: 9092, BaggageScanTopicName: "events"},
                ScannerServiceSettings: ScannerServiceSettings{
                    GRPCAddr: ":50052",
                },
            },
            want: "не указан HTTP-адрес",
        },
        {
            name: "empty gRPC address",
            cfg: Config{
                Kafka: KafkaConfig{Host: "localhost", Port: 9092, BaggageScanTopicName: "events"},
                ScannerServiceSettings: ScannerServiceSettings{
                    HTTPAddr: ":8082",
                },
            },
            want: "не указан gRPC-адрес",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.cfg.Validate()

            if err == nil || !strings.Contains(err.Error(), tt.want) {
                t.Fatalf("ожидалась ошибка %q, получено: %v", tt.want, err)
            }
        })
    }
}

func TestValidateSuccess(t *testing.T) {
    cfg := &Config{
        Kafka: KafkaConfig{
            Host:                 "localhost",
            Port:                 9092,
            BaggageScanTopicName: "baggage_scan_events",
        },
        ScannerServiceSettings: ScannerServiceSettings{
            HTTPAddr: ":8082",
            GRPCAddr: ":50052",
        },
    }

    if err := cfg.Validate(); err != nil {
        t.Fatalf("не ожидалась ошибка: %v", err)
    }
}
