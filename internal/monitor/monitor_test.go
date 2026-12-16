package monitor

import (
	"context"
	"testing"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func TestWatchInvalidInterval(t *testing.T) {
	err := New().Watch(
		context.Background(),
		"/",
		0,
		func(model.Snapshot) error {
			return nil
		},
	)

	if err == nil {
		t.Fatal(
			"expected error for non-positive interval",
		)
	}
}

func TestWatchStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	cancel()

	err := New().Watch(
		ctx,
		"/",
		time.Second,
		func(model.Snapshot) error {
			t.Fatal(
				"should not emit after cancellation",
			)
			return nil
		},
	)

	if err != nil {
		t.Fatalf(
			"expected graceful stop, got: %v",
			err,
		)
	}
}
