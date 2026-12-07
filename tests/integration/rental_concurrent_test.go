//go:build integration

package integration

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/repository"
	"github.com/ananda1farelas/sewakos-backend/app/service"
)

func TestRental_ConcurrentApprove(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Buat owner dan dua tenant.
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
			t.Fatalf("gagal membuat user %s: %v", prefix, err)
		}

		return id
	}

	ownerID := createUser("concurrent-owner")
	tenantOneID := createUser("concurrent-tenant-one")
	tenantTwoID := createUser("concurrent-tenant-two")

	// Buat satu kamar milik owner.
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
		fmt.Sprintf("CC-%d", time.Now().UnixNano()%1000000000),
		"Kamar Concurrent Test",
		"Alamat Test",
		"campur",
		1000000,
	).Scan(&roomID)

	if err != nil {
		t.Fatalf("gagal membuat kamar: %v", err)
	}

	// Kedua rental menggunakan periode yang sama.
	startDate := time.Now().AddDate(0, 0, 7).Format("2006-01-02")
	endDate := time.Now().AddDate(0, 1, 7).Format("2006-01-02")

	createRental := func(tenantID int) int {
		t.Helper()

		var id int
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
			startDate,
			1,
			endDate,
			1000000,
			"pending",
			"Concurrent approval test",
		).Scan(&id)

		if err != nil {
			t.Fatalf("gagal membuat rental: %v", err)
		}

		return id
	}

	rentalOneID := createRental(tenantOneID)
	rentalTwoID := createRental(tenantTwoID)

	// Gunakan repository dan service asli.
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

	// Mulai kedua approval secara bersamaan.
	rentalIDs := []int{rentalOneID, rentalTwoID}
	start := make(chan struct{})
	errs := make(chan error, len(rentalIDs))

	var wg sync.WaitGroup

	for _, rentalID := range rentalIDs {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			<-start

			_, err := rentalService.Approve(ctx, ownerID, id)
			errs <- err
		}(rentalID)
	}

	close(start)
	wg.Wait()
	close(errs)

	// Salah satu approval mungkin ditolak karena rental sudah
	// berubah status atau periodenya sudah terpakai.
	for err := range errs {
		if err != nil {
			t.Logf("salah satu approval tidak berhasil: %v", err)
		}
	}

	// Pastikan tepat satu rental approved dan satu rejected.
	var approvedCount, rejectedCount int

	err = testDB.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE status = 'approved'),
			COUNT(*) FILTER (WHERE status = 'rejected')
		FROM rentals
		WHERE id = ANY($1)
	`, rentalIDs).Scan(&approvedCount, &rejectedCount)

	if err != nil {
		t.Fatalf("gagal memeriksa status rental: %v", err)
	}

	if approvedCount != 1 || rejectedCount != 1 {
		t.Fatalf(
			"hasil tidak sesuai: approved=%d, rejected=%d; seharusnya masing-masing 1",
			approvedCount,
			rejectedCount,
		)
	}

	// Pastikan hanya ada satu event rental.approved.
	var approvedEventCount int

	err = testDB.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM outbox
		WHERE event_type = 'rental.approved'
		  AND payload->>'user_id' IN ($1, $2)
	`,
		fmt.Sprint(tenantOneID),
		fmt.Sprint(tenantTwoID),
	).Scan(&approvedEventCount)

	if err != nil {
		t.Fatalf("gagal memeriksa outbox: %v", err)
	}

	if approvedEventCount != 1 {
		t.Fatalf(
			"jumlah event rental.approved = %d; seharusnya 1",
			approvedEventCount,
		)
	}
}
