package notify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func TestWebhookDeduplicationAndRecovery(t *testing.T) {
	calls := 0

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				calls++

				if r.Method != http.MethodPost ||
					r.Header.Get("Content-Type") !=
						"application/json" {
					t.Errorf("unexpected webhook request")
				}

				w.WriteHeader(http.StatusNoContent)
			},
		),
	)
	defer server.Close()

	w, err := NewWebhook(
		server.URL,
		time.Second,
	)
	if err != nil {
		t.Fatal(err)
	}

	snapshot := model.Snapshot{
		Hostname: "test",
		Alerts: []model.Alert{
			{
				Metric:    "cpu",
				Value:     90,
				Threshold: 80,
			},
		},
	}

	for i := 0; i < 2; i++ {
		if err := w.Notify(
			context.Background(),
			snapshot,
		); err != nil {
			t.Fatal(err)
		}
	}

	if calls != 1 {
		t.Fatalf(
			"got %d calls; want 1",
			calls,
		)
	}

	snapshot.Alerts = nil

	if err := w.Notify(
		context.Background(),
		snapshot,
	); err != nil {
		t.Fatal(err)
	}

	snapshot.Alerts = []model.Alert{
		{
			Metric:    "cpu",
			Value:     90,
			Threshold: 80,
		},
	}

	if err := w.Notify(
		context.Background(),
		snapshot,
	); err != nil {
		t.Fatal(err)
	}

	if calls != 2 {
		t.Fatalf(
			"got %d calls; want 2",
			calls,
		)
	}
}

func TestWebhookRetryOnFailure(t *testing.T) {
	calls := 0

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				calls++

				if calls == 1 {
					w.WriteHeader(
						http.StatusServiceUnavailable,
					)
				} else {
					w.WriteHeader(
						http.StatusNoContent,
					)
				}
			},
		),
	)
	defer server.Close()

	w, err := NewWebhook(
		server.URL,
		time.Second,
	)
	if err != nil {
		t.Fatal(err)
	}

	s := model.Snapshot{
		Alerts: []model.Alert{
			{
				Metric: "disk",
				Value:  95,
			},
		},
	}

	if err := w.Notify(
		context.Background(),
		s,
	); err == nil {
		t.Fatal("expected first request to fail")
	}

	if err := w.Notify(
		context.Background(),
		s,
	); err != nil {
		t.Fatal(err)
	}

	if calls != 2 {
		t.Fatalf(
			"got %d attempts; want 2",
			calls,
		)
	}
}

func TestValidateURL(t *testing.T) {
	invalidURLs := []string{
		"",
		"file:///tmp/x",
		"https://",
		"http://user:pass@example.com",
	}

	for _, raw := range invalidURLs {
		if ValidateURL(raw) == nil {
			t.Errorf(
				"URL %q should be invalid",
				raw,
			)
		}
	}
}
