package collector

import (
	"strings"
	"testing"
	"time"
)

func TestParseNetwork(t *testing.T) {
	s := "Inter-|   Receive | Transmit\n" +
		" face |bytes packets errs drop fifo frame compressed multicast|bytes packets errs drop fifo colls carrier compressed\n" +
		"  eth0: 100 1 0 0 0 0 0 0 200 2 0 0 0 0 0 0\n"

	stats, err := ParseNetwork(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}

	if stats["eth0"].RXBytes != 100 ||
		stats["eth0"].TXBytes != 200 {
		t.Fatalf("got: %+v", stats)
	}
}

func TestNetworkRates(t *testing.T) {
	before := map[string]NetworkCounters{
		"eth0": {
			RXBytes: 100,
			TXBytes: 500,
		},
	}

	after := map[string]NetworkCounters{
		"eth0": {
			RXBytes: 300,
			TXBytes: 100,
		},
	}

	rates, err := NetworkRates(
		before,
		after,
		2*time.Second,
		"eth0",
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(rates) != 1 ||
		rates[0].RXBytesPerSecond != 100 ||
		rates[0].TXBytesPerSecond != 0 {
		t.Fatalf("got: %+v", rates)
	}

	if _, err := NetworkRates(
		before,
		after,
		time.Second,
		"bad",
	); err == nil {
		t.Fatal("expected missing interface error")
	}
}

func TestParseNetworkBadInput(t *testing.T) {
	_, err := ParseNetwork(
		strings.NewReader(
			"header1\nheader2\neth0: x\n",
		),
	)

	if err == nil {
		t.Fatal("expected parse error")
	}
}
