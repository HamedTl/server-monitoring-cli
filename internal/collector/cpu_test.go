package collector

import (
	"strings"
	"testing"
)

func TestParseCPUSample(t *testing.T) {
	sample, err := ParseCPUSample(
		strings.NewReader(
			"cpu 100 5 20 300 10 2 3 4 99 99\n",
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	if sample.Total != 444 || sample.Idle != 310 {
		t.Fatalf(
			"got %+v, want total=444 idle=310",
			sample,
		)
	}
}

func TestCPUUsage(t *testing.T) {
	usage, err := CPUUsage(
		CPUSample{Total: 1000, Idle: 700},
		CPUSample{Total: 1100, Idle: 770},
	)
	if err != nil {
		t.Fatal(err)
	}

	if usage != 30 {
		t.Fatalf(
			"got %.2f%%, want 30%%",
			usage,
		)
	}
}

func TestCPUInvalid(t *testing.T) {
	if _, err := ParseCPUSample(
		strings.NewReader("cpu broken\n"),
	); err == nil {
		t.Fatal("expected parse error")
	}

	if _, err := CPUUsage(
		CPUSample{Total: 100},
		CPUSample{Total: 100},
	); err == nil {
		t.Fatal("expected zero-delta error")
	}
}
