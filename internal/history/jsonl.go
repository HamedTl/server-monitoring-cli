package history

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

type Writer struct {
	file *os.File
}

func Open(path string) (*Writer, error) {
	if path == "" {
		return nil, fmt.Errorf(
			"log path must not be empty",
		)
	}

	f, err := os.OpenFile(
		path,
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0600,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"open history file: %w",
			err,
		)
	}

	return &Writer{
		file: f,
	}, nil
}

func (w *Writer) Append(
	s model.Snapshot,
) error {
	encoder := json.NewEncoder(w.file)

	if err := encoder.Encode(s); err != nil {
		return fmt.Errorf(
			"write history: %w",
			err,
		)
	}

	return nil
}

func (w *Writer) Close() error {
	return w.file.Close()
}
