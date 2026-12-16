package worker

import (
	"context"
	"encoding/json"
	"log"

	"github.com/ananda1farelas/sewakos-backend/app/repository"
	"github.com/hibiken/asynq"
)

type OutboxRelay struct {
	outboxRepo  repository.OutboxRepository
	queueClient *asynq.Client
	logger      *log.Logger
	batchSize   int
}

func NewOutboxRelay(
	outboxRepo repository.OutboxRepository,
	queueClient *asynq.Client,
	logger *log.Logger,
) *OutboxRelay {
	return &OutboxRelay{
		outboxRepo:  outboxRepo,
		queueClient: queueClient,
		logger:      logger,
		batchSize:   100,
	}
}

func (r *OutboxRelay) Relay(ctx context.Context) error {
	outboxes, err := r.outboxRepo.FetchUnrelayed(ctx, r.batchSize)
	if err != nil {
		return err
	}

	for _, outbox := range outboxes {
		payload := NotificationPayload{
			OutboxID:  outbox.ID,
			EventType: outbox.EventType,
			Payload:   outbox.Payload,
		}

		payloadBytes, err := json.Marshal(payload)
		if err != nil {
			return err
		}

		task := asynq.NewTask(TypeSendNotification, payloadBytes)

		_, err = r.queueClient.EnqueueContext(
			ctx,
			task,
			asynq.Queue("notifications"),
			asynq.MaxRetry(5),
		)
		if err != nil {
			r.logger.Printf(
				"failed to enqueue outbox ID %d: %v",
				outbox.ID,
				err,
			)
			continue
		}

		if err := r.outboxRepo.MarkRelayed(ctx, outbox.ID); err != nil {
			r.logger.Printf(
				"failed to mark outbox ID %d as relayed: %v",
				outbox.ID,
				err,
			)
			continue
		}

		r.logger.Printf("outbox ID %d successfully relayed", outbox.ID)
	}

	return nil
}
