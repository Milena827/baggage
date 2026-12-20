package producer

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"scanner-service/internal/models"

	"github.com/segmentio/kafka-go"
)

type testKafkaWriter struct {
	messages   []kafka.Message
	writeErr   error
	closeErr   error
	closeCalls int
}

func (w *testKafkaWriter) WriteMessages(ctx context.Context, msgs ...kafka.Message) error {
	w.messages = append(w.messages, msgs...)
	return w.writeErr
}

func (w *testKafkaWriter) Close() error {
	w.closeCalls++
	return w.closeErr
}

func TestSendScanEventSuccess(t *testing.T) {
	writer := &testKafkaWriter{}
	producer := newProducerWithWriter(writer)

	event := &models.ScanEvent{
		BaggageID:       42,
		Status:          "scanned",
		CurrentLocation: "Terminal A",
	}

	err := producer.SendScanEvent(context.Background(), event)
	if err != nil {
		t.Fatalf("не ожидалась ошибка: %v", err)
	}

	if len(writer.messages) != 1 {
		t.Fatalf("ожидалось одно Kafka-сообщение, получено: %d", len(writer.messages))
	}

	msg := writer.messages[0]

	if string(msg.Key) != "42" {
		t.Errorf("неверный ключ сообщения: %s", string(msg.Key))
	}

	var actual models.ScanEvent
	if err := json.Unmarshal(msg.Value, &actual); err != nil {
		t.Fatalf("ошибка разбора JSON: %v", err)
	}

	if !reflect.DeepEqual(actual, *event) {
		t.Errorf("данные сообщения не совпадают: ожидалось %+v, получено %+v", *event, actual)
	}
}

func TestSendScanEventWriterError(t *testing.T) {
	writer := &testKafkaWriter{
		writeErr: errors.New("kafka unavailable"),
	}
	producer := newProducerWithWriter(writer)

	err := producer.SendScanEvent(
		context.Background(),
		&models.ScanEvent{BaggageID: 42, Status: "scanned"},
	)

	if err == nil {
		t.Fatal("ожидалась ошибка отправки")
	}

	if !errors.Is(err, writer.writeErr) {
		t.Errorf("ожидалась исходная ошибка writer, получено: %v", err)
	}

	if len(writer.messages) != 1 {
		t.Errorf("ожидалась одна попытка отправки, получено: %d", len(writer.messages))
	}
}

func TestSendScanEventNilEvent(t *testing.T) {
	writer := &testKafkaWriter{}
	producer := newProducerWithWriter(writer)

	err := producer.SendScanEvent(context.Background(), nil)

	if err == nil {
		t.Fatal("ожидалась ошибка для nil-события")
	}

	if len(writer.messages) != 0 {
		t.Errorf("сообщения не должны отправляться, получено: %d", len(writer.messages))
	}
}

func TestSendScanEventNilProducer(t *testing.T) {
	var producer *Producer

	err := producer.SendScanEvent(
		context.Background(),
		&models.ScanEvent{BaggageID: 42},
	)

	if err == nil {
		t.Fatal("ожидалась ошибка для nil-producer")
	}
}

func TestSendScanEventNilWriter(t *testing.T) {
	producer := newProducerWithWriter(nil)

	err := producer.SendScanEvent(
		context.Background(),
		&models.ScanEvent{BaggageID: 42},
	)

	if err == nil {
		t.Fatal("ожидалась ошибка для nil-writer")
	}
}

func TestCloseSuccess(t *testing.T) {
	writer := &testKafkaWriter{}
	producer := newProducerWithWriter(writer)

	producer.Close()

	if writer.closeCalls != 1 {
		t.Errorf("ожидался один вызов Close, получено: %d", writer.closeCalls)
	}
}

func TestCloseWriterError(t *testing.T) {
	writer := &testKafkaWriter{
		closeErr: errors.New("close failed"),
	}
	producer := newProducerWithWriter(writer)

	producer.Close()

	if writer.closeCalls != 1 {
		t.Errorf("ожидался один вызов Close, получено: %d", writer.closeCalls)
	}
}

func TestCloseNilProducer(t *testing.T) {
	var producer *Producer

	producer.Close()
}

func TestCloseNilWriter(t *testing.T) {
	producer := newProducerWithWriter(nil)

	producer.Close()
}

func TestNewProducer(t *testing.T) {
	p := NewProducer(
		[]string{"localhost:9092"},
		"baggage_scan_events",
	)

	if p == nil {
		t.Fatal("ожидался созданный Producer")
	}

	if p.writer == nil {
		t.Fatal("ожидался созданный Kafka Writer")
	}
}
