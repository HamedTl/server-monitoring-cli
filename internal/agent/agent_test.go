package agent

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/contract"
)

func TestRetryAndAuthentication(t *testing.T) {
	attempts := 0

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				attempts++

				if r.Header.Get("Authorization") !=
					"Bearer abcdefghijklmnopqrstuvwxyz0123456789" {

					t.Error("missing bearer token")
				}

				if attempts == 1 {
					http.Error(
						w,
						"busy",
						503,
					)
					return
				}

				w.WriteHeader(201)
			},
		),
	)
	defer server.Close()

	a, err := New(Config{
		AgentID:    "server-a",
		Token:      "abcdefghijklmnopqrstuvwxyz0123456789",
		BackendURL: server.URL,
		Interval:   2 * time.Second,
		DiskPath:   "/",
	})

	if err != nil {
		t.Fatal(err)
	}

	err = a.Send(
		context.Background(),
		contract.Ingest{
			AgentID: "server-a",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if attempts != 2 {
		t.Fatalf(
			"got %d attempts",
			attempts,
		)
	}
}

func TestRejectRemotePlaintext(t *testing.T) {
	_, err := New(Config{
		AgentID:    "server-a",
		Token:      "abcdefghijklmnopqrstuvwxyz0123456789",
		BackendURL: "http://example.org",
		Interval:   2 * time.Second,
		DiskPath:   "/",
	})

	if err == nil {
		t.Fatal("expected HTTP rejection")
	}
}
