package worker

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"testing"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/hibiken/asynq"
)

type fakeNotificationRepository struct {
	claimed      bool
	err          error
	callCount    int
	notification *model.Notification
}

func (f *fakeNotificationRepository) Claim(
	ctx context.Context,
	notification *model.Notification,
) (bool, error) {
	f.callCount++
	f.notification = notification
	return f.claimed, f.err
}

func (f *fakeNotificationRepository) FindByUser(
	ctx context.Context,
	userID int,
) ([]model.Notification, error) {
	return nil, nil
}

func TestNotificationWorker_HandleSend(t *testing.T) {
	validPayload := []byte(`{
		"outbox_id": 10,
		"event_type": "rental.submitted",
		"payload": {
			"user_id": 5,
			"channel": "email",
			"subject": "Pengajuan sewa",
			"body": "Pengajuan sewa berhasil"
		}
	}`)

	tests := []struct {
		name      string
		payload   []byte
		claimed   bool
		repoErr   error
		wantErr   bool
		wantCalls int
		wantLog   string
	}{
		{
			name:      "success",
			payload:   validPayload,
			claimed:   true,
			wantCalls: 1,
			wantLog:   "mock email sent",
		},
		{
			name:      "already processed",
			payload:   validPayload,
			claimed:   false,
			wantCalls: 1,
			wantLog:   "already processed",
		},
		{
			name:      "invalid JSON task payload",
			payload:   []byte(`{invalid`),
			wantErr:   true,
			wantCalls: 0,
		},
		{
			name: "invalid outbox ID",
			payload: []byte(`{
				"outbox_id": 0,
				"payload": {}
			}`),
			wantErr:   true,
			wantCalls: 0,
		},
		{
			name: "invalid notification data",
			payload: []byte(`{
				"outbox_id": 10,
				"payload": {invalid}
			}`),
			wantErr:   true,
			wantCalls: 0,
		},
		{
			name: "incomplete notification data",
			payload: []byte(`{
				"outbox_id": 10,
				"payload": {
					"user_id": 5,
					"channel": "email"
				}
			}`),
			wantErr:   true,
			wantCalls: 0,
		},
		{
			name:      "repository claim error",
			payload:   validPayload,
			repoErr:   errors.New("database unavailable"),
			wantErr:   true,
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeNotificationRepository{
				claimed: tt.claimed,
				err:     tt.repoErr,
			}

			var logs bytes.Buffer
			logger := log.New(&logs, "", 0)

			worker := NewNotificationWorker(repo, logger)
			task := asynq.NewTask(TypeSendNotification, tt.payload)

			err := worker.HandleSend(context.Background(), task)

			if (err != nil) != tt.wantErr {
				t.Fatalf("HandleSend() error = %v, wantErr %v", err, tt.wantErr)
			}

			if repo.callCount != tt.wantCalls {
				t.Fatalf("Claim() called %d times, want %d", repo.callCount, tt.wantCalls)
			}

			if tt.wantLog != "" && !strings.Contains(logs.String(), tt.wantLog) {
				t.Errorf("log %q does not contain %q", logs.String(), tt.wantLog)
			}

			if tt.name == "success" {
				if repo.notification == nil {
					t.Fatal("expected notification to be claimed")
				}

				if repo.notification.OutboxID != 10 ||
					repo.notification.UserID != 5 ||
					repo.notification.Channel != "email" {
					t.Errorf("unexpected notification: %+v", repo.notification)
				}
			}
		})
	}
}
