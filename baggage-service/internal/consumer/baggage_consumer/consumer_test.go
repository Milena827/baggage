package baggageconsumer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"
	"testing"
	"time"

	"baggage-service/internal/models"
)

type testConsumerProcessor struct {
	called bool
	event  *models.ScanEvent
	err    error
}

func (p *testConsumerProcessor) Handle(
	ctx context.Context,
	event *models.ScanEvent,
) error {
	p.called = true
	p.event = event
	return p.err
}

func TestNewConsumer(t *testing.T) {
	processor := &testConsumerProcessor{}
	brokers := []string{"localhost:9092"}
	topic := "baggage_scan_events"

	consumer := NewConsumer(processor, brokers, topic)

	if consumer == nil {
		t.Fatal("ожидался созданный Consumer")
	}

	if consumer.baggageProcessor == nil {
		t.Fatal("ожидался установленный baggageProcessor")
	}

	if len(consumer.kafkaBroker) != 1 ||
		consumer.kafkaBroker[0] != "localhost:9092" {
		t.Errorf("неверные Kafka brokers: %v", consumer.kafkaBroker)
	}

	if consumer.topicName != topic {
		t.Errorf("ожидался topic %q, получено %q", topic, consumer.topicName)
	}
}

func TestConsumeCanceledContext(t *testing.T) {
	processor := &testConsumerProcessor{}
	consumer := NewConsumer(
		processor,
		[]string{"localhost:9092"},
		"baggage_scan_events",
	)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	consumer.Consume(ctx)

	if processor.called {
		t.Fatal("обработчик не должен вызываться при отменённом контексте")
	}
}

func TestConsumeDeadlineExceeded(t *testing.T) {
	processor := &testConsumerProcessor{}
	consumer := NewConsumer(
		processor,
		[]string{"localhost:9092"},
		"baggage_scan_events",
	)

	ctx, cancel := context.WithDeadline(
		context.Background(),
		time.Now().Add(-time.Second),
	)
	defer cancel()

	consumer.Consume(ctx)

	if processor.called {
		t.Fatal("обработчик не должен вызываться после истечения срока контекста")
	}
}

func TestWaitForRetryCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if waitForRetry(ctx) {
		t.Fatal("ожидался false при отменённом контексте")
	}
}

func TestWaitForRetryElapsed(t *testing.T) {
	ctx := context.Background()

	if !waitForRetry(ctx) {
		t.Fatal("ожидался true после завершения интервала ожидания")
	}
}

type integrationConsumerProcessor struct {
	events chan *models.ScanEvent
}

func (p *integrationConsumerProcessor) Handle(
	ctx context.Context,
	event *models.ScanEvent,
) error {
	p.events <- event
	return nil
}

func TestConsumeValidKafkaMessage(t *testing.T) {
	const (
		broker = "localhost:9092"
		topic  = "baggage_consumer_test"
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	event := models.ScanEvent{
		BaggageID:       987654,
		Status:          "scanning",
		CurrentLocation: "Test Terminal",
	}

	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("не удалось сериализовать событие: %v", err)
	}

	connection, err := kafka.DialLeader(
		ctx,
		"tcp",
		broker,
		topic,
		0,
	)
	if err != nil {
		t.Fatalf("не удалось подключиться к Kafka: %v", err)
	}
	defer connection.Close()

	if err := connection.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatalf("не удалось установить deadline: %v", err)
	}

	message := kafka.Message{
		Key:   []byte(fmt.Sprintf("%d", event.BaggageID)),
		Value: payload,
	}

	if _, err := connection.WriteMessages(message); err != nil {
		t.Fatalf("не удалось отправить сообщение в Kafka: %v", err)
	}

	processor := &integrationConsumerProcessor{
		events: make(chan *models.ScanEvent, 1),
	}

	consumer := NewConsumer(
		processor,
		[]string{broker},
		topic,
	)

	done := make(chan struct{})

	go func() {
		defer close(done)
		consumer.Consume(ctx)
	}()

	select {
	case received := <-processor.events:
		if received.BaggageID != event.BaggageID {
			t.Errorf("BaggageID: ожидалось %d, получено %d",
				event.BaggageID, received.BaggageID)
		}

		if received.Status != event.Status {
			t.Errorf("Status: ожидалось %q, получено %q",
				event.Status, received.Status)
		}

		if received.CurrentLocation != event.CurrentLocation {
			t.Errorf("CurrentLocation: ожидалось %q, получено %q",
				event.CurrentLocation, received.CurrentLocation)
		}

	case <-time.After(15 * time.Second):
		t.Fatal("Consumer не обработал сообщение за 15 секунд")
	}

	// Ожидаем завершения обработки и фиксации Kafka offset.

	time.Sleep(time.Second)

	cancel()

	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("Consumer не завершился после отмены контекста")
	}
}
