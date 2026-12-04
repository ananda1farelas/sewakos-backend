package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/repository"
	"github.com/hibiken/asynq"
)

const (
	TypeSendNotification = "notification:send"
)

type NotificationPayload struct {
	OutboxID  int             `json:"outbox_id"`
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload"`
}

type NotificationData struct {
	UserID  int    `json:"user_id"`
	Channel string `json:"channel"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type NotificationWorker struct {
	notificationRepo repository.NotificationRepository
	logger           *log.Logger
}

func NewNotificationWorker(
	notificationRepo repository.NotificationRepository,
	logger *log.Logger,
) *NotificationWorker {
	return &NotificationWorker{
		notificationRepo: notificationRepo,
		logger:           logger,
	}
}

func (w *NotificationWorker) HandleSend(
	ctx context.Context,
	task *asynq.Task,
) error {
	var taskPayload NotificationPayload

	if err := json.Unmarshal(task.Payload(), &taskPayload); err != nil {
		return fmt.Errorf("invalid notification task payload: %w", err)
	}

	if taskPayload.OutboxID <= 0 {
		return fmt.Errorf("invalid outbox ID")
	}

	var data NotificationData

	if err := json.Unmarshal(taskPayload.Payload, &data); err != nil {
		return fmt.Errorf("invalid notification data: %w", err)
	}

	if data.UserID <= 0 || data.Channel == "" ||
		data.Subject == "" || data.Body == "" {
		return fmt.Errorf("notification data is incomplete")
	}

	notification := &model.Notification{
		OutboxID: taskPayload.OutboxID,
		UserID:   data.UserID,
		Channel:  data.Channel,
		Subject:  data.Subject,
		Body:     data.Body,
	}

	claimed, err := w.notificationRepo.Claim(ctx, notification)
	if err != nil {
		return fmt.Errorf("failed to claim notification: %w", err)
	}

	if !claimed {
		w.logger.Printf(
			"notification for outbox ID %d already processed",
			taskPayload.OutboxID,
		)
		return nil
	}

	// Mock email delivery: log instead of sending a real email.
	w.logger.Printf(
		"mock email sent | event=%s | user_id=%d | subject=%s | body=%s",
		taskPayload.EventType,
		data.UserID,
		data.Subject,
		data.Body,
	)

	return nil
}
