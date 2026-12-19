package kafka

import (
	"context"
	"time"

	"github.com/Nurlan270/task-tracker-go/common/logger"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.uber.org/zap"

	"github.com/Nurlan270/task-tracker-go/user-service/internal/repository"
)

type EventEmitter struct {
	client    *kgo.Client
	eventRepo repository.EventRepository
	interval  time.Duration
}

func NewEventEmitter(client *kgo.Client, eventRepo repository.EventRepository, interval time.Duration) *EventEmitter {
	return &EventEmitter{
		client:    client,
		eventRepo: eventRepo,
		interval:  interval,
	}
}

func (ee *EventEmitter) Start(ctx context.Context) {
	log := logger.Get().SetOp("kafka.event_emitter.Start")

	log.Info("Starting event emitter")

	ticker := time.NewTicker(ee.interval)

	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Info("Shutting down event emitter")
				return

			case <-ticker.C:
				//	Get all pending events
				events, err := ee.eventRepo.GetPending(ctx)
				if err != nil {
					log.Error("failed to get pending events", zap.Error(err))
					continue
				}

				for _, ev := range events {
					//	Serialize event's payload into slice of bytes
					payload, err := ev.Payload.ToJSONBytes()
					if err != nil {
						log.Error("failed to serialize event payload", zap.Error(err))
						continue
					}

					record := &kgo.Record{
						Topic: ev.Topic,
						Key:   []byte(ev.Key),
						Value: payload,
					}

					//	Produce event into Kafka
					ee.client.Produce(ctx, record, func(record *kgo.Record, err error) {
						if err != nil {
							log.Error("failed to produce event",
								zap.Any("event", record),
								zap.Error(err),
							)
						}

						//	Mark event as published in DB
						if err = ee.eventRepo.MarkAsPublished(ctx, ev.ID); err != nil {
							log.Error("failed to mark event as published", zap.Error(err))
						}
					})
				}
			}
		}
	}()
}
