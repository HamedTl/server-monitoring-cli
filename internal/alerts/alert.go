package alerts

import (
	"fmt"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

type Thresholds struct {
	CPU    float64
	Memory float64
	Disk   float64
}

func (t Thresholds) Validate() error {
	metrics := map[string]float64{
		"cpu":    t.CPU,
		"memory": t.Memory,
		"disk":   t.Disk,
	}

	for metric, value := range metrics {
		if value < 0 ||
			value > 100 ||
			value != value {
			return fmt.Errorf(
				"%s warning threshold must be between 0 and 100",
				metric,
			)
		}
	}

	return nil
}

func Evaluate(
	s model.Snapshot,
	t Thresholds,
) ([]model.Alert, error) {
	if err := t.Validate(); err != nil {
		return nil, err
	}

	result := make([]model.Alert, 0, 3)

	metrics := []struct {
		name      string
		value     float64
		threshold float64
	}{
		{
			"cpu",
			s.CPU.UsagePercent,
			t.CPU,
		},
		{
			"memory",
			s.Memory.UsagePercent,
			t.Memory,
		},
		{
			"disk",
			s.Disk.UsagePercent,
			t.Disk,
		},
	}

	for _, m := range metrics {
		if m.threshold > 0 &&
			m.value >= m.threshold {

			result = append(result, model.Alert{
				Metric:    m.name,
				Value:     m.value,
				Threshold: m.threshold,
				Message: fmt.Sprintf(
					"%s usage %.1f%% >= %.1f%%",
					m.name,
					m.value,
					m.threshold,
				),
			})
		}
	}

	return result, nil
}
