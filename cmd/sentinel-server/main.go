package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/HamedTl/server-monitoring-cli/internal/api"
	"github.com/HamedTl/server-monitoring-cli/internal/contract"
	"github.com/HamedTl/server-monitoring-cli/internal/store"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if len(os.Args) != 2 {
		return errors.New(
			"usage: sentinel-server migrate|register-agent|serve",
		)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	db, err := store.Open(
		ctx,
		os.Getenv("DATABASE_URL"),
	)

	if err != nil {
		return err
	}
	defer db.Close()

	switch os.Args[1] {
	case "migrate":
		return db.Migrate(
			ctx,
			"migrations/001_init.sql",
		)

	case "register-agent":
		id := os.Getenv("SENTINEL_AGENT_ID")
		token := os.Getenv("SENTINEL_AGENT_TOKEN")

		if !contract.ValidID(id) ||
			len(token) < 32 {

			return errors.New(
				"set SENTINEL_AGENT_ID and SENTINEL_AGENT_TOKEN (>=32 chars)",
			)
		}

		sum := sha256.Sum256([]byte(token))

		if err := db.Register(
			ctx,
			id,
			hex.EncodeToString(sum[:]),
		); err != nil {
			return err
		}

		fmt.Println("registered agent:", id)
		return nil

	case "serve":
		readToken := os.Getenv(
			"SENTINEL_READ_TOKEN",
		)

		if len(readToken) < 32 {
			return errors.New(
				"SENTINEL_READ_TOKEN must contain at least 32 characters",
			)
		}

		address := os.Getenv(
			"SENTINEL_LISTEN_ADDR",
		)

		if address == "" {
			address = "127.0.0.1:8080"
		}

		server := &http.Server{
			Addr:              address,
			Handler:           api.New(db, readToken),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      15 * time.Second,
			IdleTimeout:       60 * time.Second,
		}

		go func() {
			<-ctx.Done()

			shutdownCtx, cancel := context.WithTimeout(
				context.Background(),
				10*time.Second,
			)
			defer cancel()

			if err := server.Shutdown(shutdownCtx); err != nil {
				log.Printf(
					"shutdown failed: %v",
					err,
				)
			}
		}()

		log.Printf(
			"sentinel-server listening on %s",
			address,
		)

		err := server.ListenAndServe()

		if err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			return err
		}

		return nil

	default:
		return errors.New(
			"usage: sentinel-server migrate|register-agent|serve",
		)
	}
}
