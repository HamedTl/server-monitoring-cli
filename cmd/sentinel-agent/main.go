package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/agent"
)

func main() {
	var c agent.Config

	flag.StringVar(
		&c.AgentID,
		"id",
		os.Getenv("SENTINEL_AGENT_ID"),
		"stable agent ID",
	)

	flag.StringVar(
		&c.BackendURL,
		"url",
		os.Getenv("SENTINEL_BACKEND_URL"),
		"backend base URL",
	)

	flag.DurationVar(
		&c.Interval,
		"interval",
		10*time.Second,
		"sampling interval (minimum 2s)",
	)

	flag.StringVar(
		&c.DiskPath,
		"path",
		"/",
		"filesystem path",
	)

	flag.Parse()

	c.Token = os.Getenv("SENTINEL_AGENT_TOKEN")

	a, err := agent.New(c)

	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	fmt.Fprintln(
		os.Stderr,
		"sentinel-agent started; Ctrl+C to stop",
	)

	err = a.Run(ctx, func(err error) {
		fmt.Fprintln(
			os.Stderr,
			"delivery:",
			err,
		)
	})

	if err != nil {
		fmt.Fprintln(os.Stderr, "agent:", err)
		os.Exit(1)
	}
}
