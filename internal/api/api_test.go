package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/contract"
	"github.com/HamedTl/server-monitoring-cli/internal/model"
	"github.com/HamedTl/server-monitoring-cli/internal/store"
)

type fakeRepo struct {
	hash  string
	saved bool
}

func (f *fakeRepo) Ping(
	context.Context,
) error {
	return nil
}

func (f *fakeRepo) AgentHash(
	context.Context,
	string,
) (string, error) {
	return f.hash, nil
}

func (f *fakeRepo) Save(
	_ context.Context,
	_ contract.Ingest,
) (bool, error) {
	if f.saved {
		return false, nil
	}

	f.saved = true
	return true, nil
}

func (f *fakeRepo) List(
	context.Context,
) ([]contract.Server, error) {
	return []contract.Server{
		{ID: "server-a"},
	}, nil
}

func (f *fakeRepo) Latest(
	context.Context,
	string,
) (contract.Ingest, error) {
	return contract.Ingest{}, store.ErrNotFound
}

func (f *fakeRepo) History(
	context.Context,
	string,
	contract.HistoryQuery,
) ([]contract.Ingest, error) {
	return []contract.Ingest{}, nil
}

func TestIngestAndAuth(t *testing.T) {
	secret := "abcdefghijklmnopqrstuvwxyz0123456789"

	digest := sha256.Sum256(
		[]byte(secret),
	)

	f := &fakeRepo{
		hash: hex.EncodeToString(digest[:]),
	}

	h := New(
		f,
		"reader-token-with-32-character-minimum",
	)

	req := contract.Ingest{
		AgentID: "server-a",
		Snapshot: model.Snapshot{
			Timestamp: time.Now().UTC(),
			Hostname:  "demo",

			Memory: model.MemoryStats{
				TotalBytes:     100,
				AvailableBytes: 30,
				UsedBytes:      70,
			},

			Disk: model.DiskStats{
				Path:       "/",
				TotalBytes: 100,
			},
		},
	}

	b, _ := json.Marshal(req)

	// First request: invalid token.
	r := httptest.NewRequest(
		"POST",
		"/api/v1/metrics",
		bytes.NewReader(b),
	)

	r.Header.Set(
		"Content-Type",
		"application/json",
	)

	r.Header.Set(
		"Authorization",
		"Bearer wrong",
	)

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if w.Code != 401 {
		t.Fatalf(
			"want 401 got %d",
			w.Code,
		)
	}

	// Second request: valid token.
	r = httptest.NewRequest(
		"POST",
		"/api/v1/metrics",
		bytes.NewReader(b),
	)

	r.Header.Set(
		"Content-Type",
		"application/json",
	)

	r.Header.Set(
		"Authorization",
		"Bearer "+secret,
	)

	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if w.Code != 201 {
		t.Fatalf(
			"want 201 got %d body %s",
			w.Code,
			w.Body.String(),
		)
	}

	// Third request: duplicate Snapshot.
	r = httptest.NewRequest(
		"POST",
		"/api/v1/metrics",
		bytes.NewReader(b),
	)

	r.Header.Set(
		"Content-Type",
		"application/json",
	)

	r.Header.Set(
		"Authorization",
		"Bearer "+secret,
	)

	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if w.Code != 200 {
		t.Fatalf(
			"duplicate must return 200, got %d",
			w.Code,
		)
	}
}

func TestReadToken(t *testing.T) {
	h := New(
		&fakeRepo{},
		"reader-token-with-32-character-minimum",
	)

	r := httptest.NewRequest(
		"GET",
		"/api/v1/servers",
		nil,
	)

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if w.Code != 401 {
		t.Fatalf(
			"want unauthorized, got %d",
			w.Code,
		)
	}

	r.Header.Set(
		"Authorization",
		"Bearer reader-token-with-32-character-minimum",
	)

	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if w.Code != 200 {
		t.Fatalf(
			"want 200, got %d",
			w.Code,
		)
	}
}

func TestHistoryValidation(t *testing.T) {
	h := New(
		&fakeRepo{},
		"reader-token-with-32-character-minimum",
	)

	r := httptest.NewRequest(
		"GET",
		"/api/v1/servers/server-a/metrics?limit=999",
		nil,
	)

	r.Header.Set(
		"Authorization",
		"Bearer reader-token-with-32-character-minimum",
	)

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if w.Code != 400 {
		t.Fatalf(
			"want 400 got %d",
			w.Code,
		)
	}
}
