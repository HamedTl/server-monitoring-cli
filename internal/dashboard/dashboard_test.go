package dashboard

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/alerts"
	"github.com/HamedTl/server-monitoring-cli/internal/model"
	"github.com/HamedTl/server-monitoring-cli/internal/monitor"
)

func TestBar(t *testing.T) {
	if got := Bar(50, 10); got != "[#####-----]" {
		t.Fatal(got)
	}

	if got := Bar(-1, 4); got != "[----]" {
		t.Fatal(got)
	}

	if got := Bar(101, 4); got != "[####]" {
		t.Fatal(got)
	}
}

func TestRender(t *testing.T) {
	s := model.Snapshot{
		Hostname: "ubuntu",
		CPU: model.CPUStats{
			UsagePercent: 55,
		},
		Network: []model.NetworkStats{
			{
				Interface: "eth0",
			},
		},
	}

	text := Render(s)

	if !strings.Contains(text, "ubuntu") ||
		!strings.Contains(text, "55.0%") ||
		!strings.Contains(text, "eth0") {

		t.Fatal(text)
	}
}

func runDashboardWithPipe(
	t *testing.T,
	data string,
	cancelNow bool,
) string {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if data != "" {
		if _, err := w.WriteString(data); err != nil {
			t.Fatal(err)
		}
	}

	if !cancelNow {
		w.Close()
	} else {
		defer w.Close()
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancel()

	if cancelNow {
		cancel()
	}

	var out bytes.Buffer

	err = Run(
		ctx,
		monitor.Options{
			Path: "/",
		},
		time.Second,
		alerts.Thresholds{},
		r,
		&out,
	)

	if err != nil {
		t.Fatalf(
			"Run error: %v",
			err,
		)
	}

	return out.String()
}

func TestRunQuitRestoresTerminal(t *testing.T) {
	output := runDashboardWithPipe(
		t,
		"q\n",
		false,
	)

	if !strings.Contains(
		output,
		"\x1b[?1049h",
	) || !strings.Contains(
		output,
		"\x1b[?1049l",
	) {
		t.Fatal(
			"terminal was not restored",
		)
	}
}

func TestRunEOFRestoresTerminal(t *testing.T) {
	output := runDashboardWithPipe(
		t,
		"",
		false,
	)

	if !strings.Contains(
		output,
		"\x1b[?1049l",
	) {
		t.Fatal(
			"terminal was not restored after EOF",
		)
	}
}

func TestRunCanceled(t *testing.T) {
	runDashboardWithPipe(
		t,
		"",
		true,
	)
}
