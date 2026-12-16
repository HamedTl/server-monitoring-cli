package health

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTP(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			},
		),
	)
	defer server.Close()

	got, err := HTTP(
		context.Background(),
		server.URL,
		time.Second,
	)

	if err != nil ||
		!got.OK ||
		got.StatusCode != 204 {
		t.Fatalf(
			"got %+v, error %v",
			got, err,
		)
	}
}

func TestHTTPDown(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				http.Error(
					w,
					"failure",
					http.StatusServiceUnavailable,
				)
			},
		),
	)
	defer server.Close()

	got, err := HTTP(
		context.Background(),
		server.URL,
		time.Second,
	)

	if err != nil ||
		got.OK ||
		got.StatusCode != 503 {
		t.Fatalf(
			"got %+v, error %v",
			got, err,
		)
	}
}

func TestTCP(t *testing.T) {
	ln, err := net.Listen(
		"tcp",
		"127.0.0.1:0",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	got, err := TCP(
		context.Background(),
		ln.Addr().String(),
		time.Second,
	)

	if err != nil || !got.OK {
		t.Fatalf(
			"got %+v, error %v",
			got, err,
		)
	}
}

func TestInvalidTargets(t *testing.T) {
	_, err := HTTP(
		context.Background(),
		"file:///tmp/x",
		time.Second,
	)

	if err == nil {
		t.Fatal("expected invalid URL")
	}

	_, err = TCP(
		context.Background(),
		"localhost:99999",
		time.Second,
	)

	if err == nil {
		t.Fatal("expected invalid port")
	}
}
