package scannerapiserver

import (
    "context"
    "errors"
    "testing"

    "scanner-service/internal/models"
    pb "scanner-service/internal/pb/scanner_api"

    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

type testScanEventProducer struct {
    event *models.ScanEvent
    err   error
    calls int
}

func (p *testScanEventProducer) SendScanEvent(ctx context.Context, event *models.ScanEvent) error {
    p.calls++
    p.event = event
    return p.err
}

func TestScanBaggageSuccess(t *testing.T) {
    producer := &testScanEventProducer{}
    server := NewServer(producer)

    req := &pb.ScanBaggageRequest{
        BaggageId:       42,
        Status:          "scanned",
        CurrentLocation: "Terminal A",
    }

    resp, err := server.ScanBaggage(context.Background(), req)

    if err != nil {
        t.Fatalf("ожидалась успешная обработка, получена ошибка: %v", err)
    }

    if resp == nil {
        t.Fatal("ожидался непустой ответ")
    }

    if producer.calls != 1 {
        t.Fatalf("ожидался один вызов producer, получено: %d", producer.calls)
    }

    if producer.event == nil {
        t.Fatal("событие не было передано в producer")
    }

    if producer.event.BaggageID != 42 ||
        producer.event.Status != "scanned" ||
        producer.event.CurrentLocation != "Terminal A" {
        t.Errorf("неверные данные события: %+v", producer.event)
    }
}

func TestScanBaggageNilRequest(t *testing.T) {
    server := NewServer(&testScanEventProducer{})

    resp, err := server.ScanBaggage(context.Background(), nil)

    if resp != nil {
        t.Fatal("ожидался пустой ответ")
    }

    if status.Code(err) != codes.InvalidArgument {
        t.Fatalf("ожидался InvalidArgument, получено: %v", err)
    }
}

func TestScanBaggageProducerNotInitialized(t *testing.T) {
    server := NewServer(nil)

    resp, err := server.ScanBaggage(
        context.Background(),
        &pb.ScanBaggageRequest{},
    )

    if resp != nil {
        t.Fatal("ожидался пустой ответ")
    }

    if status.Code(err) != codes.FailedPrecondition {
        t.Fatalf("ожидался FailedPrecondition, получено: %v", err)
    }
}

func TestScanBaggageProducerError(t *testing.T) {
    producer := &testScanEventProducer{
        err: errors.New("kafka unavailable"),
    }
    server := NewServer(producer)

    resp, err := server.ScanBaggage(
        context.Background(),
        &pb.ScanBaggageRequest{
            BaggageId: 42,
            Status:    "scanned",
        },
    )

    if resp != nil {
        t.Fatal("ожидался пустой ответ")
    }

    if status.Code(err) != codes.Unavailable {
        t.Fatalf("ожидался Unavailable, получено: %v", err)
    }

    if producer.calls != 1 {
        t.Fatalf("ожидался один вызов producer, получено: %d", producer.calls)
    }
}
