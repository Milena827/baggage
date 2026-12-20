package producer

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"

	"scanner-service/internal/models"

	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
)

type kafkaWriter interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

type Producer struct {
	writer kafkaWriter
}

func NewProducer(brokers []string, topic string) *Producer {
	writer := &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  topic,
		AllowAutoTopicCreation: true,
	}

	return newProducerWithWriter(writer)
}

func newProducerWithWriter(writer kafkaWriter) *Producer {
	return &Producer{
		writer: writer,
	}
}

func (p *Producer) SendScanEvent(ctx context.Context, event *models.ScanEvent) error {
	if p == nil || p.writer == nil {
		return errors.New("Kafka producer не инициализирован")
	}

	if event == nil {
		return errors.New("событие сканирования не может быть nil")
	}

	data, err := json.Marshal(event)
	if err != nil {
		return errors.Wrap(err, "ошибка маршалинга события")
	}

	msg := kafka.Message{
		Key:   []byte(strconv.FormatUint(event.BaggageID, 10)),
		Value: data,
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		return errors.Wrap(err, "ошибка отправки в Kafka")
	}

	return nil
}

func (p *Producer) Close() {
	if p == nil || p.writer == nil {
		return
	}

	if err := p.writer.Close(); err != nil {
		slog.Error("ошибка закрытия Kafka producer", "err", err)
	}
}
