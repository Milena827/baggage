package baggageconsumer

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"baggage-service/internal/models"

	"github.com/segmentio/kafka-go"
)

type missingBaggageProcessor struct {
	calls chan *models.ScanEvent
}

func (p *missingBaggageProcessor) Handle(
	ctx context.Context,
	event *models.ScanEvent,
) error {
	p.calls <- event
	return models.ErrBaggageNotFound
}

func TestConsumeMissingBaggage(t *testing.T) {
	const (
		broker = "localhost:9092"
		topic  = "baggage_missing_test_v2"
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	event := models.ScanEvent{
		BaggageID:       uint64(time.Now().UnixNano()),
		Status:          "scanning",
		CurrentLocation: "Coverage Test",
	}

	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}

	writer := &kafka.Writer{
		Addr:     kafka.TCP(broker),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
	defer writer.Close()

	writeCtx, writeCancel := context.WithTimeout(ctx, 10*time.Second)
	defer writeCancel()

	if err := writer.WriteMessages(writeCtx, kafka.Message{
		Key:   []byte(fmt.Sprintf("%d", event.BaggageID)),
		Value: payload,
	}); err != nil {
		t.Fatalf("не удалось отправить тестовое сообщение: %v", err)
	}

	processor := &missingBaggageProcessor{
		calls: make(chan *models.ScanEvent, 1),
	}

	consumer := NewConsumer(processor, []string{broker}, topic)
	done := make(chan struct{})

	go func() {
		defer close(done)
		consumer.Consume(ctx)
	}()

	select {
	case received := <-processor.calls:
		if received.BaggageID != event.BaggageID {
			t.Errorf("ожидался BaggageID %d, получен %d",
				event.BaggageID, received.BaggageID)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("Consumer не обработал сообщение")
	}
	time.Sleep(1 * time.Second)
	cancel()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Consumer не завершился после отмены контекста")
	}
}

func TestConsumeInvalidJSON(t *testing.T) {
	const (
		broker = "localhost:9092"
		topic  = "baggage_invalid_json_test_v2"
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	writer := &kafka.Writer{
		Addr:     kafka.TCP(broker),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
	defer writer.Close()

	writeCtx, writeCancel := context.WithTimeout(ctx, 10*time.Second)
	defer writeCancel()

	if err := writer.WriteMessages(writeCtx, kafka.Message{
		Key:   []byte("invalid-json"),
		Value: []byte("{invalid json"),
	}); err != nil {
		t.Fatalf("не удалось отправить сообщение: %v", err)
	}

	processor := &testConsumerProcessor{}
	consumer := NewConsumer(processor, []string{broker}, topic)

	done := make(chan struct{})
	go func() {
		defer close(done)
		consumer.Consume(ctx)
	}()

	time.Sleep(2 * time.Second)
	cancel()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Consumer не завершился")
	}

	if processor.called {
		t.Fatal("обработчик не должен вызываться для некорректного JSON")
	}
}

type retryFailProcessor struct {
	calls chan struct{}
}

func (p *retryFailProcessor) Handle(
	ctx context.Context,
	event *models.ScanEvent,
) error {
	select {
	case p.calls <- struct{}{}:
	default:
	}
	return fmt.Errorf("temporary processing error")
}

func TestConsumeRetryCanceled(t *testing.T) {
	const (
		broker = "localhost:9092"
		topic  = "baggage_consumer_retry_test"
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	event := models.ScanEvent{
		BaggageID:       uint64(time.Now().UnixNano()),
		Status:          "scanning",
		CurrentLocation: "Retry Coverage Test",
	}

	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}

	writer := &kafka.Writer{
		Addr:     kafka.TCP(broker),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
	defer writer.Close()

	writeCtx, writeCancel := context.WithTimeout(ctx, 10*time.Second)
	defer writeCancel()

	if err := writer.WriteMessages(writeCtx, kafka.Message{
		Key:   []byte(fmt.Sprintf("%d", event.BaggageID)),
		Value: payload,
	}); err != nil {
		t.Fatalf("не удалось отправить сообщение: %v", err)
	}

	processor := &retryFailProcessor{
		calls: make(chan struct{}, 1),
	}

	consumer := NewConsumer(processor, []string{broker}, topic)

	done := make(chan struct{})
	go func() {
		defer close(done)
		consumer.Consume(ctx)
	}()

	select {
	case <-processor.calls:
		cancel()
	case <-time.After(10 * time.Second):
		cancel()
		t.Fatal("обработчик не получил сообщение")
	}

	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("Consumer не завершился после отмены во время retry")
	}
}
