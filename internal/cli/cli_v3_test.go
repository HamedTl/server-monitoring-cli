package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestV3VersionAndHelp(t *testing.T) {
	var out, stderr bytes.Buffer

	code := Run(
		context.Background(),
		[]string{"--version"},
		&out,
		&stderr,
	)

	if code != 0 ||
		!strings.Contains(
			out.String(),
			"3.0.0",
		) {
		t.Fatalf(
			"version: code=%d output=%q",
			code,
			out.String(),
		)
	}

	out.Reset()

	code = Run(
		context.Background(),
		[]string{"--help"},
		&out,
		&stderr,
	)

	if code != 0 ||
		!strings.Contains(
			out.String(),
			"dashboard",
		) {
		t.Fatalf(
			"help: code=%d output=%q",
			code,
			out.String(),
		)
	}
}

func TestV3InvalidFlags(t *testing.T) {
	t.Setenv("SENTINEL_WEBHOOK_URL", "")

	cases := [][]string{
		{
			"dashboard",
			"--interval",
			"0s",
		},
		{
			"dashboard",
			"--json",
		},
		{
			"watch",
			"--webhook",
			"file:///tmp/alert",
		},
	}

	for _, args := range cases {
		code := Run(
			context.Background(),
			args,
			&bytes.Buffer{},
			&bytes.Buffer{},
		)

		if code != 2 {
			t.Errorf(
				"args %v: got exit %d, want 2",
				args,
				code,
			)
		}
	}
}
