package pgstorage

import (
	"context"
	"fmt"
	"testing"

	"baggage-service/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

const testDatabaseURL = "postgres://admin:admin@localhost:5433/baggage_test_db?sslmode=disable"

func newTestStorage(t *testing.T) *PGstorage {
	t.Helper()

	storage, err := NewPGStorge(testDatabaseURL)
	if err != nil {
		t.Fatalf("ошибка подключения к тестовой БД: %v", err)
	}

	t.Cleanup(storage.Close)
	return storage
}

func TestNewPGStorage(t *testing.T) {
	storage, err := NewPGStorge(testDatabaseURL)
	if err != nil {
		t.Fatalf("ошибка создания PostgreSQL Storage: %v", err)
	}
	if storage == nil {
		t.Fatal("ожидался созданный PGstorage")
	}
	if storage.db == nil {
		t.Fatal("ожидался созданный пул соединений")
	}

	storage.Close()
}

func TestRegisterBaggage(t *testing.T) {
	storage := newTestStorage(t)
	ctx := context.Background()

	info := &models.BaggageInfo{
		OwnerName:       "Test Passenger",
		FlightNumber:    "SU123",
		Status:          "registered",
		CurrentLocation: "Check-in",
	}

	id, err := storage.RegisterBaggage(ctx, info)
	if err != nil {
		t.Fatalf("ошибка регистрации багажа: %v", err)
	}
	if id == 0 {
		t.Fatal("ожидался ненулевой ID")
	}

	t.Cleanup(func() {
		_, _ = storage.db.Exec(ctx, "DELETE FROM baggage WHERE id = $1", id)
	})

	actual, err := storage.GetBaggageByID(ctx, id)
	if err != nil {
		t.Fatalf("ошибка получения зарегистрированного багажа: %v", err)
	}

	if actual.OwnerName != info.OwnerName {
		t.Errorf("OwnerName: ожидалось %q, получено %q", info.OwnerName, actual.OwnerName)
	}
	if actual.FlightNumber != info.FlightNumber {
		t.Errorf("FlightNumber: ожидалось %q, получено %q", info.FlightNumber, actual.FlightNumber)
	}
	if actual.Status != info.Status {
		t.Errorf("Status: ожидалось %q, получено %q", info.Status, actual.Status)
	}
	if actual.CurrentLocation != info.CurrentLocation {
		t.Errorf("CurrentLocation: ожидалось %q, получено %q", info.CurrentLocation, actual.CurrentLocation)
	}
}

func TestGetBaggageByIDNotFound(t *testing.T) {
	storage := newTestStorage(t)
	ctx := context.Background()

	id := uint64(2147483647)

	info, err := storage.GetBaggageByID(ctx, id)

	if err != models.ErrBaggageNotFound {
		t.Fatalf("ожидалась ErrBaggageNotFound, получено: %v", err)
	}
	if info != nil {
		t.Errorf("ожидался nil, получено: %+v", info)
	}
}

func TestUpdateBaggageStatus(t *testing.T) {
	storage := newTestStorage(t)
	ctx := context.Background()

	info := &models.BaggageInfo{
		OwnerName:       "Update Passenger",
		FlightNumber:    "SU456",
		Status:          "registered",
		CurrentLocation: "Check-in",
	}

	id, err := storage.RegisterBaggage(ctx, info)
	if err != nil {
		t.Fatalf("ошибка регистрации тестового багажа: %v", err)
	}
	t.Cleanup(func() {
		_, _ = storage.db.Exec(ctx, "DELETE FROM baggage WHERE id = $1", id)
	})

	err = storage.UpdateBaggageStatus(ctx, id, "loaded", "Aircraft")
	if err != nil {
		t.Fatalf("ошибка обновления багажа: %v", err)
	}

	actual, err := storage.GetBaggageByID(ctx, id)
	if err != nil {
		t.Fatalf("ошибка получения обновлённого багажа: %v", err)
	}

	if actual.Status != "loaded" {
		t.Errorf("ожидался статус loaded, получено %q", actual.Status)
	}
	if actual.CurrentLocation != "Aircraft" {
		t.Errorf("ожидалось местоположение Aircraft, получено %q", actual.CurrentLocation)
	}
}

func TestUpdateBaggageStatusNotFound(t *testing.T) {
	storage := newTestStorage(t)
	ctx := context.Background()

	id := uint64(2147483647)

	err := storage.UpdateBaggageStatus(ctx, id, "loaded", "Aircraft")

	if err != models.ErrBaggageNotFound {
		t.Fatalf("ожидалась ErrBaggageNotFound, получено: %v", err)
	}
}

func newUnavailableStorage(t *testing.T) *PGstorage {
	t.Helper()

	pool, err := pgxpool.New(
		context.Background(),
		"postgres://admin:admin@127.0.0.1:1/baggage_test_db?sslmode=disable",
	)
	if err != nil {
		t.Fatalf("ошибка создания тестового пула: %v", err)
	}

	t.Cleanup(pool.Close)

	return &PGstorage{db: pool}
}

func TestRegisterBaggageDatabaseError(t *testing.T) {
	storage := newUnavailableStorage(t)

	info := &models.BaggageInfo{
		OwnerName:    "Test Passenger",
		FlightNumber: "SU123",
		Status:       "registered",
	}

	id, err := storage.RegisterBaggage(context.Background(), info)

	if err == nil {
		t.Fatal("ожидалась ошибка подключения к БД")
	}
	if id != 0 {
		t.Errorf("ожидался ID 0, получено %d", id)
	}
}

func TestGetBaggageByIDDatabaseError(t *testing.T) {
	storage := newUnavailableStorage(t)

	info, err := storage.GetBaggageByID(context.Background(), 123)

	if err == nil {
		t.Fatal("ожидалась ошибка подключения к БД")
	}
	if info != nil {
		t.Errorf("ожидался nil, получено: %+v", info)
	}
}

func TestUpdateBaggageStatusDatabaseError(t *testing.T) {
	storage := newUnavailableStorage(t)

	err := storage.UpdateBaggageStatus(context.Background(), 123, "loaded", "Aircraft")

	if err == nil {
		t.Fatal("ожидалась ошибка подключения к БД")
	}
}

func TestNewPGStorageInvalidConfig(t *testing.T) {
	_, err := NewPGStorge("invalid-connection-string")

	if err == nil {
		t.Fatal("ожидалась ошибка некорректной строки подключения")
	}
}

func TestNewPGStorageInitTablesError(t *testing.T) {
	_, err := NewPGStorge(
		fmt.Sprintf(
			"postgres://admin:admin@127.0.0.1:1/baggage_test_db?sslmode=disable&connect_timeout=1",
		),
	)

	if err == nil {
		t.Fatal("ожидалась ошибка создания таблицы при недоступной БД")
	}
}
