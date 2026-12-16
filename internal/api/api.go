package api

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/contract"
	"github.com/HamedTl/server-monitoring-cli/internal/store"
)

type Repository interface {
	Ping(context.Context) error

	AgentHash(
		context.Context,
		string,
	) (string, error)

	Save(
		context.Context,
		contract.Ingest,
	) (bool, error)

	List(
		context.Context,
	) ([]contract.Server, error)

	Latest(
		context.Context,
		string,
	) (contract.Ingest, error)

	History(
		context.Context,
		string,
		contract.HistoryQuery,
	) ([]contract.Ingest, error)
}

type Handler struct {
	Repo      Repository
	ReadToken string
}

func New(
	repo Repository,
	readToken string,
) http.Handler {
	h := &Handler{
		Repo:      repo,
		ReadToken: readToken,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", h.health)

	mux.HandleFunc(
		"POST /api/v1/metrics",
		h.ingest,
	)

	mux.HandleFunc(
		"GET /api/v1/servers",
		h.servers,
	)

	mux.HandleFunc(
		"GET /api/v1/servers/{id}/latest",
		h.latest,
	)

	mux.HandleFunc(
		"GET /api/v1/servers/{id}/metrics",
		h.history,
	)

	return mux
}

func respond(
	w http.ResponseWriter,
	code int,
	v any,
) {
	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(code)

	_ = json.NewEncoder(w).Encode(v)
}

func fail(
	w http.ResponseWriter,
	code int,
	msg string,
) {
	respond(
		w,
		code,
		map[string]string{
			"error": msg,
		},
	)
}

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")

	if !strings.HasPrefix(h, "Bearer ") {
		return ""
	}

	return strings.TrimPrefix(h, "Bearer ")
}

func equalToken(a, b string) bool {
	ah := sha256.Sum256([]byte(a))
	bh := sha256.Sum256([]byte(b))

	return a != "" &&
		b != "" &&
		subtle.ConstantTimeCompare(
			ah[:],
			bh[:],
		) == 1
}

func (h *Handler) reader(
	w http.ResponseWriter,
	r *http.Request,
) bool {
	if !equalToken(
		bearer(r),
		h.ReadToken,
	) {
		fail(w, 401, "unauthorized")
		return false
	}

	return true
}

func (h *Handler) health(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx, cancel := context.WithTimeout(
		r.Context(),
		2*time.Second,
	)
	defer cancel()

	if err := h.Repo.Ping(ctx); err != nil {
		fail(w, 503, "database unavailable")
		return
	}

	respond(
		w,
		200,
		map[string]string{
			"status": "ok",
		},
	)
}

func (h *Handler) ingest(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !strings.HasPrefix(
		strings.ToLower(
			r.Header.Get("Content-Type"),
		),
		"application/json",
	) {
		fail(
			w,
			415,
			"content-type must be application/json",
		)
		return
	}

	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		1<<20,
	)

	var req contract.Ingest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		fail(
			w,
			400,
			"invalid JSON or oversized body",
		)
		return
	}

	var extra any

	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		fail(w, 400, "multiple JSON values")
		return
	}

	if err := req.Validate(time.Now().UTC()); err != nil {
		fail(w, 422, err.Error())
		return
	}

	token := bearer(r)

	hash, err := h.Repo.AgentHash(
		r.Context(),
		req.AgentID,
	)

	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			fail(w, 401, "unauthorized")
		} else {
			fail(w, 503, "storage unavailable")
		}
		return
	}

	if token == "" {
		fail(w, 401, "unauthorized")
		return
	}

	got := sha256.Sum256([]byte(token))

	want, err := hex.DecodeString(hash)

	if err != nil ||
		len(want) != 32 ||
		subtle.ConstantTimeCompare(
			got[:],
			want,
		) != 1 {
		fail(w, 401, "unauthorized")
		return
	}

	created, err := h.Repo.Save(
		r.Context(),
		req,
	)

	if err != nil {
		fail(w, 503, "storage unavailable")
		return
	}

	if created {
		respond(
			w,
			201,
			map[string]string{
				"status": "created",
			},
		)
	} else {
		respond(
			w,
			200,
			map[string]string{
				"status": "duplicate",
			},
		)
	}
}

func (h *Handler) servers(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !h.reader(w, r) {
		return
	}

	data, err := h.Repo.List(r.Context())

	if err != nil {
		fail(w, 503, "storage unavailable")
		return
	}

	respond(w, 200, data)
}

func (h *Handler) latest(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !h.reader(w, r) {
		return
	}

	id := r.PathValue("id")

	if !contract.ValidID(id) {
		fail(w, 400, "invalid id")
		return
	}

	data, err := h.Repo.Latest(
		r.Context(),
		id,
	)

	if errors.Is(err, store.ErrNotFound) {
		fail(w, 404, "not found")
		return
	}

	if err != nil {
		fail(w, 503, "storage unavailable")
		return
	}

	respond(w, 200, data)
}

func (h *Handler) history(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !h.reader(w, r) {
		return
	}

	id := r.PathValue("id")

	if !contract.ValidID(id) {
		fail(w, 400, "invalid id")
		return
	}

	now := time.Now().UTC()

	q := contract.HistoryQuery{
		From:  now.Add(-time.Hour),
		To:    now,
		Limit: 100,
	}

	args := r.URL.Query()

	if v := args.Get("from"); v != "" {
		d, err := time.Parse(
			time.RFC3339,
			v,
		)
		if err != nil {
			fail(w, 400, "invalid from")
			return
		}
		q.From = d
	}

	if v := args.Get("to"); v != "" {
		d, err := time.Parse(
			time.RFC3339,
			v,
		)
		if err != nil {
			fail(w, 400, "invalid to")
			return
		}
		q.To = d
	}

	if q.From.After(q.To) {
		fail(w, 400, "from exceeds to")
		return
	}

	if v := args.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)

		if err != nil || n < 1 || n > 100 {
			fail(w, 400, "limit must be 1..100")
			return
		}

		q.Limit = n
	}

	if v := args.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)

		if err != nil || n < 0 || n > 10000 {
			fail(w, 400, "offset must be 0..10000")
			return
		}

		q.Offset = n
	}

	data, err := h.Repo.History(
		r.Context(),
		id,
		q,
	)

	if err != nil {
		fail(w, 503, "storage unavailable")
		return
	}

	respond(w, 200, data)
}
