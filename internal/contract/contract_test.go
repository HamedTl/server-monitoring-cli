package contract

import (
	"testing"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func TestValidate(t *testing.T) {
	v := Ingest{
		AgentID: "server-a",
		Snapshot: model.Snapshot{
			Timestamp: time.Now().UTC(),
			Hostname:  "demo",

			Memory: model.MemoryStats{
				TotalBytes:     100,
				AvailableBytes: 40,
				UsedBytes:      60,
			},

			Disk: model.DiskStats{
				Path:       "/",
				TotalBytes: 100,
			},
		},
	}

	if err := v.Validate(time.Now().UTC()); err != nil {
		t.Fatal(err)
	}

	v.AgentID = "../../bad"

	if err := v.Validate(time.Now().UTC()); err == nil {
		t.Fatal("expected bad ID")
	}
}
