package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/model"
)

func TestRentalService_Submit(t *testing.T) {
	t.Run("success creates rental log and outbox", func(t *testing.T) {
		store := newFakeRentalStore()

		service := NewRentalService(
			&fakeRoomRepository{store: store},
			&fakeRentalRepository{store: store},
			&fakeRentalLogRepository{store: store},
			&fakeOutboxRepository{store: store},
		)

		startDate := time.Now().AddDate(0, 0, 7)
		startDate = time.Date(
			startDate.Year(), startDate.Month(), startDate.Day(),
			0, 0, 0, 0, time.Local,
		)

		rental, err := service.Submit(
			context.Background(),
			20,
			RentalSubmitRequest{
				RoomID:         1,
				StartDate:      startDate,
				DurationMonths: 2,
				Note:           "Kamar dekat kampus",
			},
		)

		if err != nil {
			t.Fatalf("Submit() error = %v", err)
		}
		if rental == nil {
			t.Fatal("Submit() returned nil rental")
		}
		if rental.ID != 1 || rental.TenantID != 20 || rental.RoomID != 1 {
			t.Errorf("unexpected rental identity: %+v", rental)
		}
		if rental.Status != "pending" {
			t.Errorf("Status = %q, want pending", rental.Status)
		}
		if rental.TotalPrice != 1000000 {
			t.Errorf("TotalPrice = %d, want 1000000", rental.TotalPrice)
		}
		if rental.DurationMonths != 2 || rental.Note != "Kamar dekat kampus" {
			t.Errorf("unexpected rental details: %+v", rental)
		}

		if len(store.logs) != 1 {
			t.Fatalf("logs count = %d, want 1", len(store.logs))
		}
		if store.logs[0].ToStatus != "pending" || store.logs[0].ActorID != 20 {
			t.Errorf("unexpected rental log: %+v", store.logs[0])
		}

		if len(store.outboxes) != 1 {
			t.Fatalf("outboxes count = %d, want 1", len(store.outboxes))
		}
		if store.outboxes[0].EventType != "rental.submitted" {
			t.Errorf("EventType = %q, want rental.submitted", store.outboxes[0].EventType)
		}

		var payload map[string]any
		if err := json.Unmarshal(store.outboxes[0].Payload, &payload); err != nil {
			t.Fatalf("unmarshal outbox payload: %v", err)
		}
		if payload["user_id"] != float64(20) {
			t.Errorf("payload user_id = %v, want 20", payload["user_id"])
		}
		if payload["channel"] != "email" {
			t.Errorf("payload channel = %v, want email", payload["channel"])
		}
	})

	t.Run("rejects inactive room", func(t *testing.T) {
		store := newFakeRentalStore()
		store.room.IsActive = false

		service := NewRentalService(
			&fakeRoomRepository{store: store},
			&fakeRentalRepository{store: store},
			&fakeRentalLogRepository{store: store},
			&fakeOutboxRepository{store: store},
		)

		rental, err := service.Submit(
			context.Background(),
			20,
			RentalSubmitRequest{
				RoomID:         1,
				StartDate:      time.Now().AddDate(0, 0, 7),
				DurationMonths: 2,
			},
		)

		if err == nil {
			t.Fatal("Submit() error = nil, want error")
		}
		if rental != nil {
			t.Errorf("rental = %+v, want nil", rental)
		}
		if len(store.rentals) != 0 || len(store.logs) != 0 || len(store.outboxes) != 0 {
			t.Error("rejected submission must not create rental, log, or outbox")
		}
	})

	t.Run("rejects overlapping rental", func(t *testing.T) {
		store := newFakeRentalStore()
		store.hasOverlap = true

		service := NewRentalService(
			&fakeRoomRepository{store: store},
			&fakeRentalRepository{store: store},
			&fakeRentalLogRepository{store: store},
			&fakeOutboxRepository{store: store},
		)

		rental, err := service.Submit(
			context.Background(),
			20,
			RentalSubmitRequest{
				RoomID:         1,
				StartDate:      time.Now().AddDate(0, 0, 7),
				DurationMonths: 2,
			},
		)

		if err == nil {
			t.Fatal("Submit() error = nil, want error")
		}
		if rental != nil {
			t.Errorf("rental = %+v, want nil", rental)
		}
		if len(store.rentals) != 0 || len(store.logs) != 0 || len(store.outboxes) != 0 {
			t.Error("overlapping submission must not create rental, log, or outbox")
		}
	})
}

func TestRentalService_Approve(t *testing.T) {
	t.Run("success approves rental and creates log and outbox", func(t *testing.T) {
		store := newFakeRentalStore()

		store.rentals[1] = &model.Rental{
			ID:        1,
			TenantID:  20,
			RoomID:    1,
			StartDate: time.Now().AddDate(0, 0, 7),
			EndDate:   time.Now().AddDate(0, 2, 7),
			Status:    "pending",
		}

		service := NewRentalService(
			&fakeRoomRepository{store: store},
			&fakeRentalRepository{store: store},
			&fakeRentalLogRepository{store: store},
			&fakeOutboxRepository{store: store},
		)

		rental, err := service.Approve(context.Background(), 10, 1)

		if err != nil {
			t.Fatalf("Approve() error = %v", err)
		}
		if rental == nil {
			t.Fatal("Approve() returned nil rental")
		}
		if rental.Status != "approved" {
			t.Errorf("Status = %q, want approved", rental.Status)
		}
		if store.rentals[1].Status != "approved" {
			t.Errorf("stored status = %q, want approved", store.rentals[1].Status)
		}

		if len(store.logs) != 1 {
			t.Fatalf("logs count = %d, want 1", len(store.logs))
		}
		if store.logs[0].ToStatus != "approved" {
			t.Errorf("log ToStatus = %q, want approved", store.logs[0].ToStatus)
		}
		if store.logs[0].ActorID != 10 {
			t.Errorf("log ActorID = %d, want 10", store.logs[0].ActorID)
		}

		if len(store.outboxes) != 1 {
			t.Fatalf("outboxes count = %d, want 1", len(store.outboxes))
		}
		if store.outboxes[0].EventType != "rental.approved" {
			t.Errorf("EventType = %q, want rental.approved", store.outboxes[0].EventType)
		}

		var payload map[string]any
		if err := json.Unmarshal(store.outboxes[0].Payload, &payload); err != nil {
			t.Fatalf("unmarshal outbox payload: %v", err)
		}
		if payload["user_id"] != float64(20) {
			t.Errorf("payload user_id = %v, want 20", payload["user_id"])
		}
	})

	t.Run("rejects approval by another owner", func(t *testing.T) {
		store := newFakeRentalStore()

		store.rentals[1] = &model.Rental{
			ID:        1,
			TenantID:  20,
			RoomID:    1,
			StartDate: time.Now().AddDate(0, 0, 7),
			EndDate:   time.Now().AddDate(0, 2, 7),
			Status:    "pending",
		}

		service := NewRentalService(
			&fakeRoomRepository{store: store},
			&fakeRentalRepository{store: store},
			&fakeRentalLogRepository{store: store},
			&fakeOutboxRepository{store: store},
		)

		rental, err := service.Approve(context.Background(), 99, 1)

		if err == nil {
			t.Fatal("Approve() error = nil, want forbidden error")
		}
		if rental != nil {
			t.Errorf("rental = %+v, want nil", rental)
		}
		if store.rentals[1].Status != "pending" {
			t.Errorf("stored status = %q, want pending", store.rentals[1].Status)
		}
		if len(store.logs) != 0 || len(store.outboxes) != 0 {
			t.Error("failed approval must not create log or outbox")
		}
	})
}
