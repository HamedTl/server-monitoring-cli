package output

import (
	"encoding/json"
	"io"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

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
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")

	return encoder.Encode(value)
}

func WriteJSONLine(
	w io.Writer,
	s model.Snapshot,
) error {
	return json.NewEncoder(w).Encode(s)
}
