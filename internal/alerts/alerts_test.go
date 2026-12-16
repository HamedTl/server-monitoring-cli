package alerts

import (
	"testing"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func TestEvaluate(t *testing.T) {
	s := model.Snapshot{
		CPU: model.CPUStats{
			UsagePercent: 82,
		},
		Memory: model.MemoryStats{
			UsagePercent: 40,
		},
		Disk: model.DiskStats{
			UsagePercent: 90,
		},
	}

	thresholds := Thresholds{
		CPU:    80,
		Memory: 50,
		Disk:   90,
	}

	found, err := Evaluate(s, thresholds)
	if err != nil {
		t.Fatal(err)
	}

	if len(found) != 2 ||
		found[0].Metric != "cpu" ||
		found[1].Metric != "disk" {
		t.Fatalf(
			"unexpected alerts: %+v",
			found,
		)
	}

	_, err = Evaluate(
		s,
		Thresholds{CPU: -1},
	)

	if err == nil {
		t.Fatal(
			"negative threshold should fail",
		)
	}
}
