package output

import (
	"encoding/json"
	"io"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func WriteValueJSON(
	w io.Writer,
	value any,
) error {
	encoder := json.NewEncoder(w)

	encoder.SetIndent("", "  ")

	return encoder.Encode(value)
}

func WriteJSON(
	w io.Writer,
	section string,
	s model.Snapshot,
) error {
	var value any = s

	switch section {
	case "cpu":
		value = s.CPU

	case "memory":
		value = s.Memory

	case "disk":
		value = s.Disk

	case "system":
		value = model.SystemStats{
			Hostname:      s.Hostname,
			UptimeSeconds: s.UptimeSeconds,
			LoadAverage:   s.LoadAverage,
		}

	case "network":
		value = s.Network
	}

	return WriteValueJSON(w, value)
}

func WriteJSONLine(
	w io.Writer,
	s model.Snapshot,
) error {
	return json.NewEncoder(w).Encode(s)
}
