package output

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func TestWriteJSON(t *testing.T) {
	s := model.Snapshot{
		Timestamp: time.Date(
			2026, 1, 1,
			10, 0, 0, 0,
			time.UTC,
		),
		Hostname: "test-server",
	}

	var buffer bytes.Buffer

	err := WriteJSON(
		&buffer,
		"status",
		s,
	)

	if err != nil {
		t.Fatal(err)
	}

	var decoded map[string]any

	err = json.Unmarshal(
		buffer.Bytes(),
		&decoded,
	)

	if err != nil {
		t.Fatal(err)
	}

	if decoded["hostname"] != "test-server" ||
		decoded["cpu"] == nil {
		t.Fatalf(
			"unexpected json: %v",
			decoded,
		)
	}
}
