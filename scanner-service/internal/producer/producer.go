package producer

import (
	"context"
	"encoding/json"

	"scanner-service/internal/models"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
	topic  string
}

func NewProducer(brokers []string, topic string) *Producer {
	writer := &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  topic,
		AllowAutoTopicCreation: true,
	}

	return &Producer{
		writer: writer,
		topic:  topic,
	}
}

func (p *Producer) SendScanEvent(ctx context.Context, event *models.ScanEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return errors.Wrap(err, "ошибка маршалинга события")
	}

	msg := kafka.Message{
		Key:   []byte(string(rune(event.BaggageID))),
		Value: data,
	}

	err = p.writer.WriteMessages(ctx, msg)
	if err != nil {
		return errors.Wrap(err, "ошибка отправки в kafka")
	}
	return nil
}

func (p *Producer) Close() {
	p.writer.Close()
}
