package contract

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

var idPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)

type Ingest struct {
	AgentID  string         `json:"agent_id"`
	Snapshot model.Snapshot `json:"snapshop"`
}

type Server struct {
	ID       string     `json:"id"`
	Hostname string     `json:"hostname"`
	LastSeen *time.Time `json:"last_seen,omitempty"`
}

type HistoryQuery struct {
	From   time.Time
	To     time.Time
	Limit  int
	Offset int
}

func ValidID(id string) bool {
	return idPattern.MatchString(id)
}

func (r Ingest) Validate(now time.Time) error {
	if !ValidID(r.AgentID) {
		return errors.New("invalid agent_id")
	}

	s := r.Snapshot

	if s.Timestamp.IsZero() ||
		s.Timestamp.After(now.Add(5*time.Minute)) ||
		s.Timestamp.Before(now.Add(-24*time.Hour)) {
		return errors.New("snapshot timestamp outside accepted window")
	}

	if len(s.Hostname) == 0 || len(s.Hostname) > 255 {
		return errors.New("invalid hostname")
	}

	validPercent := func(x float64) bool {
		return !math.IsNaN(x) &&
			!math.IsInf(x, 0) &&
			x >= 0 &&
			x <= 100
	}

	if !validPercent(s.CPU.UsagePercent) ||
		!validPercent(s.Memory.UsagePercent) ||
		!validPercent(s.Disk.UsagePercent) {
		return errors.New("percent outside 0..100")
	}

	if s.Memory.TotalBytes == 0 ||
		s.Memory.AvailableBytes > s.Memory.TotalBytes ||
		s.Memory.UsedBytes > s.Memory.TotalBytes {
		return errors.New("invalid memory counters")
	}

	if s.Disk.TotalBytes == 0 ||
		len(s.Disk.Path) == 0 {
		return errors.New("invalid disk metrics")
	}

	if len(s.Network) > 128 {
		return errors.New("too many network interfaces")
	}

	for _, n := range s.Network {
		if len(n.Interface) == 0 ||
			len(n.Interface) > 64 ||
			n.RXBytes > math.MaxInt64 ||
			n.TXBytes > math.MaxInt64 ||
			math.IsNaN(n.RXBytesPerSecond) ||
			math.IsNaN(n.TXBytesPerSecond) ||
			math.IsInf(n.RXBytesPerSecond, 0) ||
			math.IsInf(n.TXBytesPerSecond, 0) ||
			n.RXBytesPerSecond < 0 ||
			n.TXBytesPerSecond < 0 {
			return fmt.Errorf("invalid network interface metrics")
		}
	}

	return nil
}
