package baggageconsumer

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/segmentio/kafka-go"
)

type BaggageUpdater interface {
	UpdateBaggageStatus(ctx context.Context, id uint64, status, location string) error
}

type Consumer struct {
	reader  *kafka.Reader
	updater BaggageUpdater
}

func NewConsumer(brokers []string, topic string, updater BaggageUpdater) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  "baggage-service-group",
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	return &Consumer{
		reader:  reader,
		updater: updater,
	}
}

// ScanEvent - структура сообщения от сканера
type ScanEvent struct {
	BaggageID       uint64 `json:"baggage_id"`
	Status          string `json:"status"`
	CurrentLocation string `json:"current_location"`
}

func (c *Consumer) Start(ctx context.Context) {
	slog.Info("Kafka consumer started, waiting for messages...")
	for {
		m, err := c.reader.ReadMessage(ctx)
		if err != nil {
			slog.Error("error reading message from kafka", "err", err)
			break
		}

		var event ScanEvent
		if err := json.Unmarshal(m.Value, &event); err != nil {
			slog.Error("error unmarshaling scan event", "err", err)
			continue
		}

		slog.Info("received scan event", "baggage_id", event.BaggageID, "location", event.CurrentLocation)

		if err := c.updater.UpdateBaggageStatus(ctx, event.BaggageID, event.Status, event.CurrentLocation); err != nil {
			slog.Error("error updating baggage status", "err", err)
		}
	}
}

func (c *Consumer) Close() {
	c.reader.Close()
}
