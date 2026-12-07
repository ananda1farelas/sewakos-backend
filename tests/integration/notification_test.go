//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/repository"
)

func TestClaim_OnlyOnce(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	email := fmt.Sprintf("claim-%d@test.local", time.Now().UnixNano())

	var userID int
	err := testDB.QueryRow(ctx, `
		INSERT INTO users (name, email, password)
		VALUES ($1, $2, $3)
		RETURNING id
	`, "Claim Test", email, "test-password").Scan(&userID)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	payload, err := json.Marshal(map[string]string{
		"message": "integration test",
	})
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	var outboxID int
	err = testDB.QueryRow(ctx, `
		INSERT INTO outbox (event_type, payload)
		VALUES ($1, $2)
		RETURNING id
	`, "test.claim", payload).Scan(&outboxID)
	if err != nil {
		t.Fatalf("failed to create outbox: %v", err)
	}

	notificationRepo := repository.NewNotificationRepository(testDB)

	notification := &model.Notification{
		OutboxID: outboxID,
		UserID:   userID,
		Channel:  "email",
		Subject:  "Test notification",
		Body:     "Testing exactly-once claim",
	}

	firstClaim, err := notificationRepo.Claim(ctx, notification)
	if err != nil {
		t.Fatalf("first claim returned error: %v", err)
	}
	if !firstClaim {
		t.Fatal("expected first claim to succeed")
	}

	secondNotification := &model.Notification{
		OutboxID: outboxID,
		UserID:   userID,
		Channel:  "email",
		Subject:  "Duplicate notification",
		Body:     "This should not be inserted",
	}

	secondClaim, err := notificationRepo.Claim(ctx, secondNotification)
	if err != nil {
		t.Fatalf("second claim returned error: %v", err)
	}
	if secondClaim {
		t.Fatal("expected second claim to be rejected")
	}

	var count int
	err = testDB.QueryRow(ctx, `
		SELECT COUNT(*) FROM notifications WHERE outbox_id = $1
	`, outboxID).Scan(&count)
	if err != nil {
		t.Fatalf("failed to count notifications: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected exactly 1 notification, got %d", count)
	}
}
