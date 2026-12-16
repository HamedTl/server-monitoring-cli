package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

type Webhook struct {
	url    string
	client *http.Client
	active map[string]bool
}

type Payload struct {
	Event     string        `json:"event"`
	Timestamp time.Time     `json:"timestamp"`
	Hostname  string        `json:"hostname"`
	Alert     []model.Alert `json:"alerts"`
}

func ValidateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil ||
		u.Hostname() == "" ||
		(u.Scheme != "http" && u.Scheme != "https") ||
		u.User != nil {
		return fmt.Errorf("webhook URL must be an absolute http(s) URL without userinfo")
	}

	return nil
}

func NewWebhook(raw string, timeout time.Duration) (*Webhook, error) {
	if err := ValidateURL(raw); err != nil {
		return nil, err
	}

	if timeout <= 0 {
		return nil, fmt.Errorf("webhook timeout must be positive")
	}

	return &Webhook{
		url: raw,
		client: &http.Client{
			Timeout: timeout,
		},
		active: make(map[string]bool),
	}, nil
}

func (w *Webhook) Notify(ctx context.Context, s model.Snapshot) error {
	current := make(map[string]bool)
	fresh := make([]model.Alert, 0, len(s.Alerts))

	for _, alert := range s.Alerts {
		current[alert.Metric] = true
		if !w.active[alert.Metric] {
			fresh = append(fresh, alert)
		}
	}

	if len(fresh) == 0 {
		w.active = current
		return nil
	}

	payload := Payload{
		Event:     "threshold_triggered",
		Timestamp: s.Timestamp,
		Hostname:  s.Hostname,
		Alert:     fresh,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode webhook payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("prepare webhook request: %w", err)
	}

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	resp, err := w.client.Do(req)
	if err != nil {
		for metric := range current {
			if !w.active[metric] {
				delete(current, metric)
			}
		}

		w.active = current

		return fmt.Errorf("webhook delivery failed (network or timeout)")
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 ||
		resp.StatusCode >= 300 {
		for metric := range current {
			if !w.active[metric] {
				delete(current, metric)
			}
		}

		w.active = current
		return fmt.Errorf("webhook returned HTTP %d", resp.StatusCode)
	}

	w.active = current

	return nil
}
