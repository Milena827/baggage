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
database:
  host: localhost
  port: 5432
  username: admin
  password: secret
  name: baggage_db
  ssl_mode: disable

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0

kafka:
  host: localhost
  port: 9092
  baggageScanTopicName: baggage_scan_events

BaggageServiceSettings:
  minOwnerNameLen: 2
  maxOwnerNameLen: 100
  minFlightNumberLen: 3
  maxFlightNumberLen: 10
`

	if err := os.WriteFile(filename, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(filename)
	if err != nil {
		t.Fatalf("не ожидалась ошибка загрузки: %v", err)
	}

	if cfg == nil {
		t.Fatal("ожидалась созданная конфигурация")
	}

	if cfg.Database.Host != "localhost" ||
		cfg.Database.Port != 5432 ||
		cfg.Database.Username != "admin" ||
		cfg.Database.DBName != "baggage_db" {
		t.Errorf("неверные настройки Database: %+v", cfg.Database)
	}

	if cfg.Redis.Host != "localhost" || cfg.Redis.Port != 6379 {
		t.Errorf("неверные настройки Redis: %+v", cfg.Redis)
	}

	if cfg.Kafka.Host != "localhost" ||
		cfg.Kafka.Port != 9092 ||
		cfg.Kafka.BaggageScanTopicName != "baggage_scan_events" {
		t.Errorf("неверные настройки Kafka: %+v", cfg.Kafka)
	}

	if cfg.BaggageServiceSettings.MinOwnerNameLen != 2 ||
		cfg.BaggageServiceSettings.MaxOwnerNameLen != 100 ||
		cfg.BaggageServiceSettings.MinFlightNumberLen != 3 ||
		cfg.BaggageServiceSettings.MaxFlightNumberLen != 10 {
		t.Errorf("неверные настройки BaggageServiceSettings: %+v", cfg.BaggageServiceSettings)
	}
}

func TestLoadConfigFileNotFound(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.yaml")

	cfg, err := LoadConfig(filename)

	if err == nil {
		t.Fatal("ожидалась ошибка отсутствующего файла")
	}

	if cfg != nil {
		t.Fatal("при ошибке ожидался nil-config")
	}

	if !strings.Contains(err.Error(), "failed to read config file") {
		t.Errorf("неверное сообщение ошибки: %v", err)
	}
}

func TestLoadConfigInvalidYAML(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "invalid.yaml")

	content := `
database:
  host: [invalid
`

	if err := os.WriteFile(filename, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(filename)

	if err == nil {
		t.Fatal("ожидалась ошибка разбора YAML")
	}

	if cfg != nil {
		t.Fatal("при ошибке ожидался nil-config")
	}

	if !strings.Contains(err.Error(), "failed to unmarshal YAML") {
		t.Errorf("неверное сообщение ошибки: %v", err)
	}
}

func TestLoadConfigEmptyFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "empty.yaml")

	if err := os.WriteFile(filename, []byte(""), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(filename)
	if err != nil {
		t.Fatalf("пустой YAML должен разбираться без ошибки: %v", err)
	}

	if cfg == nil {
		t.Fatal("ожидалась созданная конфигурация")
	}
}
