//go:build integration

package integration

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var testDB *pgxpool.Pool

func TestMain(m *testing.M) {
	if err := godotenv.Overload("../../.env.test"); err != nil {
		fmt.Fprintf(os.Stderr, "gagal membaca .env.test: %v\n", err)
		os.Exit(1)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL wajib diisi")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "DATABASE_URL tidak valid: %v\n", err)
		os.Exit(1)
	}

	if !strings.HasSuffix(poolConfig.ConnConfig.Database, "_test") {
		fmt.Fprintln(os.Stderr, "integration test hanya boleh menggunakan database berakhiran _test")
		os.Exit(1)
	}

	testDB, err = pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "gagal membuat koneksi database: %v\n", err)
		os.Exit(1)
	}

	if err := testDB.Ping(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "gagal menghubungkan database: %v\n", err)
		testDB.Close()
		os.Exit(1)
	}

	if err := runMigrations(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "gagal menjalankan migration: %v\n", err)
		testDB.Close()
		os.Exit(1)
	}

	code := m.Run()
	testDB.Close()
	os.Exit(code)
}

func runMigrations(ctx context.Context) error {
	files, err := filepath.Glob("../../migrations/*.up.sql")
	if err != nil {
		return err
	}

	sort.Strings(files)
	if len(files) == 0 {
		return fmt.Errorf("file migration tidak ditemukan")
	}

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return err
		}

		if _, err := testDB.Exec(ctx, string(content)); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(file), err)
		}
	}

	return nil
}
