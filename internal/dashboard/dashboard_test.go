package dashboard

import (
	"strings"
	"testing"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func TestBar(t *testing.T) {
	got := Bar(50, 10)

	if got != "[#####-----]" {
		t.Fatalf(
			"got %q",
			got,
		)
	}

	got = Bar(-4, 4)

	if got != "[----]" {
		t.Fatalf(
			"got %q",
			got,
		)
	}

	got = Bar(200, 4)

	if got != "[####]" {
		t.Fatalf(
			"got %q",
			got,
		)
	}
}

func TestRender(t *testing.T) {
	text := Render(model.Snapshot{
		Hostname: "ubuntu",
		CPU: model.CPUStats{
			UsagePercent: 55,
		},
		Network: []model.NetworkStats{
			{
				Interface: "eth0",
			},
		},
	})

	if !strings.Contains(text, "ubuntu") ||
		!strings.Contains(text, "eth0") ||
		!strings.Contains(text, "55.0%") {

		t.Fatal(text)
	}
}
