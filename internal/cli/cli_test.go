package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestHelp(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Run(
		context.Background(),
		[]string{"--help"},
		&out,
		&errOut,
	)

	if code != 0 ||
		!strings.Contains(
			out.String(),
			"Commands:",
		) {
		t.Fatalf(
			"code=%d stdout=%q stderr=%q",
			code,
			out.String(),
			errOut.String(),
		)
	}
}

func TestInvalidCommand(t *testing.T) {
	code := Run(
		context.Background(),
		[]string{"bad-command"},
		&bytes.Buffer{},
		&bytes.Buffer{},
	)

	if code != 2 {
		t.Fatalf(
			"code=%d; want 2",
			code,
		)
	}
}

func TestInvalidWatchInterval(t *testing.T) {
	code := Run(
		context.Background(),
		[]string{
			"watch",
			"--interval",
			"0s",
		},
		&bytes.Buffer{},
		&bytes.Buffer{},
	)

	if code != 2 {
		t.Fatalf(
			"code=%d; want 2",
			code,
		)
	}
}

func TestInvalidV2Flags(t *testing.T) {
	cases := [][]string{
		{
			"network",
			"--interval",
			"-1s",
		},
		{
			"network",
			"--bad",
		},
		{
			"processes",
			"--sort",
			"invalid",
		},
		{
			"processes",
			"--limit",
			"0",
		},
		{
			"status",
			"--cpu-warning",
			"101",
		},
		{
			"check",
		},
		{
			"check",
			"--url",
			"http://a",
			"--tcp",
			"localhost:80",
		},
		{
			"check",
			"--tcp",
			"localhost:80",
			"--timeout",
			"0",
		},
	}

	for _, args := range cases {
		got := Run(
			context.Background(),
			args,
			&bytes.Buffer{},
			&bytes.Buffer{},
		)

		if got != 2 {
			t.Errorf(
				"args=%q: got exit=%d, want 2",
				args,
				got,
			)
		}
	}
}
