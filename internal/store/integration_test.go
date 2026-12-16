package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/contract"
	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func TestPostgresIntegration(t *testing.T) {
	dsn := os.Getenv(
		"SENTINEL_TEST_DATABASE_URL",
	)

	if dsn == "" {
		t.Skip(
			"set SENTINEL_TEST_DATABASE_URL for PostgreSQL integration test",
		)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		20*time.Second,
	)
	defer cancel()

	db, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	err = db.Migrate(
		ctx,
		"../../migrations/001_init.sql",
	)

	if err != nil {
		t.Fatal(err)
	}

	id := "integration-test-" +
		time.Now().Format("150405")

	if err := db.Register(
		ctx,
		id,
		"test-hash",
	); err != nil {
		t.Fatal(err)
	}

	defer db.DB.ExecContext(
		context.Background(),
		"DELETE FROM agents WHERE id=$1",
		id,
	)

	x := contract.Ingest{
		AgentID: id,

		Snapshot: model.Snapshot{
			Timestamp: time.Now().UTC(),
			Hostname:  "test-host",

			Memory: model.MemoryStats{
				TotalBytes:     100,
				AvailableBytes: 50,
			},

			Disk: model.DiskStats{
				Path:       "/",
				TotalBytes: 100,
			},
		},
	}

	// First insert.
	created, err := db.Save(ctx, x)

	if err != nil || !created {
		t.Fatalf(
			"first insert: %v %v",
			created,
			err,
		)
	}

	// Duplicate insert.
	created, err = db.Save(ctx, x)

	if err != nil || created {
		t.Fatalf(
			"duplicate: %v %v",
			created,
			err,
		)
	}

	// Read latest Snapshot.
	got, err := db.Latest(ctx, id)

	if err != nil ||
		got.Snapshot.Hostname != "test-host" {
		t.Fatalf(
			"latest: %+v %v",
			got,
			err,
		)
	}

	// Read history.
	hist, err := db.History(
		ctx,
		id,
		contract.HistoryQuery{
			From:  time.Now().Add(-time.Hour),
			To:    time.Now().Add(time.Hour),
			Limit: 10,
		},
	)

	if err != nil || len(hist) != 1 {
		t.Fatalf(
			"history: %d %v",
			len(hist),
			err,
		)
	}
}
