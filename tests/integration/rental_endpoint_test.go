//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/repository"
	"github.com/ananda1farelas/sewakos-backend/app/service"
	"github.com/ananda1farelas/sewakos-backend/config"
	"github.com/ananda1farelas/sewakos-backend/helper"
	"github.com/ananda1farelas/sewakos-backend/middleware"
	"github.com/ananda1farelas/sewakos-backend/route"
)

func TestApproveEndpoint_WritesOutboxOnlyOnSuccess(t *testing.T) {
	config.Env = &config.Config{
		JWTSecret: os.Getenv("JWT_SECRET"),
	}

	if config.Env.JWTSecret == "" {
		t.Fatal("JWT_SECRET belum tersedia")
	}

	ctx := t.Context()

	// Buat user untuk pengujian.
	createUser := func(prefix string) int {
		t.Helper()

		email := fmt.Sprintf("%s-%d@test.local", prefix, time.Now().UnixNano())

		var id int
		err := testDB.QueryRow(ctx, `
			INSERT INTO users (name, email, password)
			VALUES ($1, $2, $3)
			RETURNING id
		`, prefix, email, "test-password").Scan(&id)

		if err != nil {
			t.Fatalf("gagal membuat user: %v", err)
		}

		return id
	}

	ownerID := createUser("endpoint-owner")
	otherOwnerID := createUser("endpoint-other-owner")
	tenantOneID := createUser("endpoint-tenant-one")
	tenantTwoID := createUser("endpoint-tenant-two")

	// Buat kamar milik owner pertama.
	var roomID int
	err := testDB.QueryRow(ctx, `
		INSERT INTO kos_rooms (
			owner_id, code, name, address,
			gender_type, price_per_month
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`,
		ownerID,
		fmt.Sprintf("EP-%d", time.Now().UnixNano()%1000000000),
		"Endpoint Test Room",
		"Alamat Test",
		"campur",
		1000000,
	).Scan(&roomID)

	if err != nil {
		t.Fatalf("gagal membuat kamar: %v", err)
	}

	// Buat dua rental dengan periode berbeda.
	createRental := func(tenantID int, start time.Time) int {
		t.Helper()

		var id int
		end := start.AddDate(0, 1, 0)

		err := testDB.QueryRow(ctx, `
			INSERT INTO rentals (
				tenant_id, room_id, start_date,
				duration_months, end_date,
				total_price, status, note
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id
		`,
			tenantID,
			roomID,
			start.Format("2006-01-02"),
			1,
			end.Format("2006-01-02"),
			1000000,
			"pending",
			"Endpoint integration test",
		).Scan(&id)

		if err != nil {
			t.Fatalf("gagal membuat rental: %v", err)
		}

		return id
	}

	baseDate := time.Now().UTC().AddDate(0, 2, 0)
	successRentalID := createRental(tenantOneID, baseDate)
	failedRentalID := createRental(tenantTwoID, baseDate.AddDate(0, 2, 0))

	// Siapkan service dan route asli.
	txManager := repository.NewTxManager(testDB)
	roomRepo := repository.NewRoomRepository(testDB, txManager)
	rentalRepo := repository.NewRentalRepository(testDB)
	rentalLogRepo := repository.NewRentalLogRepository(testDB)
	outboxRepo := repository.NewOutboxRepository(testDB)

	rentalService := service.NewRentalService(
		roomRepo,
		rentalRepo,
		rentalLogRepo,
		outboxRepo,
	)

	permissions := helper.NewPermissionSet(map[string][]string{
		"owner": {"rental:decide"},
	})

	app := config.NewFiberApp()
	api := app.Group("/api/v1", middleware.RequireAuth)
	route.RegisterRentalRoutes(api, rentalService, permissions)

	// Helper untuk membuat token dan mengirim request approval.
	approveRequest := func(userID, rentalID int) *http.Response {
		t.Helper()

		token, err := helper.GenerateAccessToken(
			userID,
			"owner",
			config.Env.JWTSecret,
			time.Hour,
		)
		if err != nil {
			t.Fatalf("gagal membuat access token: %v", err)
		}

		url := "/api/v1/rentals/" + strconv.Itoa(rentalID) + "/approve"
		req := httptest.NewRequest(http.MethodPost, url, nil)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("gagal mengirim request: %v", err)
		}

		return resp
	}

	countOutbox := func() int {
		t.Helper()

		var count int
		err := testDB.QueryRow(ctx, `
			SELECT COUNT(*) FROM outbox
		`).Scan(&count)

		if err != nil {
			t.Fatalf("gagal menghitung outbox: %v", err)
		}

		return count
	}

	initialOutboxCount := countOutbox()

	// Kasus 1: owner yang benar berhasil menyetujui rental.
	successResponse := approveRequest(ownerID, successRentalID)
	defer successResponse.Body.Close()

	if successResponse.StatusCode != http.StatusOK {
		t.Fatalf(
			"approval seharusnya berhasil dengan status 200, mendapat %d",
			successResponse.StatusCode,
		)
	}

	afterSuccessCount := countOutbox()

	if afterSuccessCount != initialOutboxCount+1 {
		t.Fatalf(
			"outbox seharusnya bertambah 1 setelah approval berhasil: sebelum=%d, sesudah=%d",
			initialOutboxCount,
			afterSuccessCount,
		)
	}

	// Kasus 2: owner yang salah mencoba menyetujui rental.
	failedResponse := approveRequest(otherOwnerID, failedRentalID)
	defer failedResponse.Body.Close()

	if failedResponse.StatusCode != http.StatusForbidden {
		t.Fatalf(
			"approval oleh owner yang salah seharusnya mendapat 403, mendapat %d",
			failedResponse.StatusCode,
		)
	}

	afterFailureCount := countOutbox()

	if afterFailureCount != afterSuccessCount {
		t.Fatalf(
			"outbox tidak boleh bertambah setelah approval gagal: sebelum=%d, sesudah=%d",
			afterSuccessCount,
			afterFailureCount,
		)
	}
}
