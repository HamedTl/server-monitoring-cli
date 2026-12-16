package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/contract"
	"github.com/HamedTl/server-monitoring-cli/internal/monitor"
)

type Config struct {
	AgentID    string
	Token      string
	BackendURL string
	Interval   time.Duration
	DiskPath   string
}

type Agent struct {
	Config Config
	Client *http.Client
}

func New(c Config) (*Agent, error) {
	if !contract.ValidID(c.AgentID) {
		return nil, errors.New("invalid agent ID")
	}

	if len(c.Token) < 32 {
		return nil, errors.New(
			"agent token must be at least 32 characters",
		)
	}

	u, err := url.Parse(c.BackendURL)

	if err != nil ||
		u.Host == "" ||
		u.User != nil ||
		u.RawQuery != "" ||
		u.Fragment != "" ||
		u.Path != "" ||
		(u.Scheme != "https" && u.Scheme != "http") {

		return nil, errors.New("invalid backend URL")
	}

	if u.Scheme == "http" &&
		!localHost(u.Hostname()) {
		return nil, errors.New(
			"plain HTTP permitted only for localhost; use HTTPS remotely",
		)
	}

	if c.Interval < 2*time.Second || c.DiskPath == "" {
		return nil, errors.New(
			"interval must be >=2s and disk path required",
		)
	}

	return &Agent{
		Config: c,
		Client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}, nil
}

func localHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}

	ip := net.ParseIP(host)

	return ip != nil && ip.IsLoopback()
}

// Send sends exactly one logical snapshot.
// Temporary failures are retried up to three times.
func (a *Agent) Send(
	ctx context.Context,
	req contract.Ingest,
) error {
	b, err := json.Marshal(req)
	if err != nil {
		return err
	}

	endpoint := strings.TrimRight(
		a.Config.BackendURL,
		"/",
	) + "/api/v1/metrics"

	for attempt := 0; attempt < 3; attempt++ {
		request, err := http.NewRequestWithContext(
			ctx,
			http.MethodPost,
			endpoint,
			bytes.NewReader(b),
		)

		if err != nil {
			return err
		}

		request.Header.Set(
			"Authorization",
			"Bearer "+a.Config.Token,
		)

		request.Header.Set(
			"Content-Type",
			"application/json",
		)

		response, err := a.Client.Do(request)

		retry := false

		if err == nil {
			// Limit discarded response body.
			io.Copy(
				io.Discard,
				io.LimitReader(response.Body, 4096),
			)
			response.Body.Close()

			if response.StatusCode == 200 ||
				response.StatusCode == 201 {
				return nil
			}

			retry = response.StatusCode == 429 ||
				response.StatusCode >= 500

			if !retry {
				return fmt.Errorf(
					"backend rejected sample: HTTP %d",
					response.StatusCode,
				)
			}
		} else {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			retry = true
		}

		if !retry {
			return errors.New(
				"nonretryable delivery failure",
			)
		}

		if attempt == 2 {
			return fmt.Errorf(
				"backend delivery failed after 3 attempts",
			)
		}

		// Exponential backoff: 500ms, 1s.
		wait := time.Duration(1<<attempt) *
			500 * time.Millisecond

		timer := time.NewTimer(wait)

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()

		case <-timer.C:
		}
	}

	return errors.New("unreachable")
}

// Run collects and sends metrics until canceled.
func (a *Agent) Run(
	ctx context.Context,
	report func(error),
) error {
	for {
		if ctx.Err() != nil {
			return nil
		}

		snapshot, err := monitor.New().CollectWithOptions(
			ctx,
			monitor.Options{
				Path: a.Config.DiskPath,
			},
		)

		if err == nil {
			err = a.Send(
				ctx,
				contract.Ingest{
					AgentID:  a.Config.AgentID,
					Snapshot: snapshot,
				},
			)
		}

		if ctx.Err() != nil {
			return nil
		}

		if err != nil && report != nil {
			report(err)
		}

		timer := time.NewTimer(a.Config.Interval)

		select {
		case <-ctx.Done():
			timer.Stop()
			return nil

		case <-timer.C:
		}
	}
}
