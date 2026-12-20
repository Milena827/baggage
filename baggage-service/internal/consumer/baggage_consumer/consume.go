package baggageconsumer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"baggage-service/internal/models"

	"github.com/segmentio/kafka-go"
)

const retryInterval = 5 * time.Second

func (c *Consumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.kafkaBroker,
		GroupID:  "BaggageService_group",
		Topic:    c.topicName,
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	defer r.Close()

	slog.Info("Kafka consumer started, waiting for messages...")

	for {
		message, err := r.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				slog.Info("Kafka consumer stopped")
				return
			}

			slog.Error("error fetching message from kafka", "err", err)
			return
		}

		var event models.ScanEvent
		if err := json.Unmarshal(message.Value, &event); err != nil {
			slog.Error("invalid scan event JSON",
				"err", err,
				"partition", message.Partition,
				"offset", message.Offset,
			)

			if err := r.CommitMessages(ctx, message); err != nil {
				slog.Error("error committing invalid message", "err", err)
				return
			}

			continue
		}

		slog.Info("received scan event",
			"baggage_id", event.BaggageID,
			"location", event.CurrentLocation,
			"status", event.Status,
		)

		baggageNotFound := false

		for {
			err := c.baggageProcessor.Handle(ctx, &event)

			if err == nil {
				break
			}

			if errors.Is(err, models.ErrBaggageNotFound) {
				slog.Error("baggage not found, skipping scan event",
					"baggage_id", event.BaggageID,
					"offset", message.Offset,
				)

				if commitErr := r.CommitMessages(ctx, message); commitErr != nil {
					slog.Error("error committing event for missing baggage",
						"err", commitErr,
					)
					return
				}

				baggageNotFound = true
				break
			}

			slog.Error("error processing scan event, retrying",
				"baggage_id", event.BaggageID,
				"err", err,
			)

			if !waitForRetry(ctx) {
				slog.Info("Kafka consumer stopped during retry")
				return
			}
		}

		if baggageNotFound {
			continue
		}

		if err := r.CommitMessages(ctx, message); err != nil {
			slog.Error("error committing processed message",
				"baggage_id", event.BaggageID,
				"err", err,
			)
			return
		}

		slog.Info("scan event processed and committed",
			"baggage_id", event.BaggageID,
			"offset", message.Offset,
		)
	}
}

func waitForRetry(ctx context.Context) bool {
	timer := time.NewTimer(retryInterval)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
