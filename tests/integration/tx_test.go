//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/repository"
)

func TestWithTx_RollsBackEveryStep(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	txManager := repository.NewTxManager(testDB)

	email := fmt.Sprintf("rollback-%d@test.local", time.Now().UnixNano())

	expectedErr := errors.New("simulated failure")

	err := txManager.WithTx(ctx, func(tx repository.DBTX) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO users (name, email, password)
			VALUES ($1, $2, $3)
		`, "Rollback Test", email, "test-password")
		if err != nil {
			return err
		}

		// Sengaja gagalkan transaksi setelah INSERT.
		return expectedErr
	})

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}

	var count int
	err = testDB.QueryRow(ctx,
		`SELECT COUNT(*) FROM users WHERE email = $1`,
		email,
	).Scan(&count)
	if err != nil {
		t.Fatalf("failed to check rollback result: %v", err)
	}

	if count != 0 {
		t.Fatalf("expected inserted user to be rolled back, found %d row(s)", count)
	}
}
