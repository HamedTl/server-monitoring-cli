package history

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func TestAppend(t *testing.T) {
	path := filepath.Join(
		t.TempDir(),
		"history.jsonl",
	)

	w, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		err := w.Append(model.Snapshot{
			Hostname: "test-server",
		})

		if err != nil {
			t.Fatal(err)
		}
	}

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	count := 0

	for scanner.Scan() {
		var snapshot model.Snapshot

		err := json.Unmarshal(
			scanner.Bytes(),
			&snapshot,
		)

		if err != nil {
			t.Fatal(err)
		}

		if snapshot.Hostname != "test-server" {
			t.Fatal("wrong hostname")
		}

		count++
	}

	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}

	if count != 2 {
		t.Fatalf(
			"got %d JSONL records",
			count,
		)
	}
}
