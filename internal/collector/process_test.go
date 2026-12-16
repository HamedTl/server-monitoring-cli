package collector

import (
	"strings"
	"testing"
)

func TestParseProcessStat(t *testing.T) {
	fields := make([]string, 20)

	for i := range fields {
		fields[i] = "0"
	}

	fields[0] = "S"
	fields[11] = "100"
	fields[12] = "50"
	fields[19] = "999"

	line := "123 (my process) " +
		strings.Join(fields, " ")

	p, err := ParseProcessStat(line)
	if err != nil {
		t.Fatal(err)
	}

	if p.PID != 123 ||
		p.Name != "my process" ||
		p.CPUJiffies != 150 ||
		p.StartTime != 999 {
		t.Fatalf("unexpected: %+v", p)
	}

	line = "123 (cmd) weird) " +
		strings.Join(fields, " ")

	p, err = ParseProcessStat(line)

	if err != nil || p.Name != "cmd) weird" {
		t.Fatalf("unexpected: %+v: %v", p, err)
	}
}

func TestProcessRSS(t *testing.T) {
	rss, err := ParseProcessRSS(
		"Name:\ttest\nVmRSS:\t2048 kB\n",
	)

	if err != nil || rss != 2048*1024 {
		t.Fatalf("got %d %v", rss, err)
	}

	if _, err = ParseProcessRSS(
		"VmRSS: invalid kB",
	); err == nil {
		t.Fatal("expected error")
	}
}

func TestProcessUsage(t *testing.T) {
	before := map[int]ProcessSample{
		1: {
			PID:        1,
			CPUJiffies: 100,
			StartTime:  50,
		},
	}

	after := map[int]ProcessSample{
		1: {
			PID:        1,
			CPUJiffies: 120,
			StartTime:  50,
			RSSBytes:   4096,
		},
	}

	result, err := ProcessUsage(
		before,
		after,
		100,
		4,
		"cpu",
		3,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 1 ||
		result[0].CPUPercent != 80 {
		t.Fatalf(
			"bad CPU percentage: %+v",
			result,
		)
	}

	p := after[1]
	p.StartTime = 90
	after[1] = p

	result, err = ProcessUsage(
		before,
		after,
		100,
		4,
		"memory",
		1,
	)

	if err != nil || result[0].CPUPercent != 0 {
		t.Fatal(
			"reused PID produced a CPU delta",
		)
	}
}
