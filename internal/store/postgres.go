package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/contract"
)

var ErrNotFound = errors.New("record not found")

type Postgres struct {
	DB *sql.DB
}

func Open(ctx context.Context, dsn string) (*Postgres, error) {
	if dsn == "" {
		return nil, errors.New("DATABASE_URL required")
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(
		ctx,
		5*time.Second,
	)
	defer cancel()

	if err = db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("database ping: %w", err)
	}

	return &Postgres{DB: db}, nil
}

func (p *Postgres) Close() error {
	return p.DB.Close()
}

func (p *Postgres) Ping(ctx context.Context) error {
	return p.DB.PingContext(ctx)
}

func (p *Postgres) Migrate(
	ctx context.Context,
	filename string,
) error {
	content, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, statement := range strings.Split(
		string(content),
		";",
	) {
		if strings.TrimSpace(statement) == "" {
			continue
		}

		if _, err := tx.ExecContext(
			ctx,
			statement,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (p *Postgres) Register(
	ctx context.Context,
	id, hash string,
) error {
	_, err := p.DB.ExecContext(
		ctx,
		`INSERT INTO agents(id,token_hash)
         VALUES($1,$2)
         ON CONFLICT(id)
         DO UPDATE SET token_hash=EXCLUDED.token_hash`,
		id,
		hash,
	)

	return err
}

func (p *Postgres) AgentHash(
	ctx context.Context,
	id string,
) (string, error) {
	var hash string

	err := p.DB.QueryRowContext(
		ctx,
		"SELECT token_hash FROM agents WHERE id=$1",
		id,
	).Scan(&hash)

	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}

	return hash, err
}

func (p *Postgres) Save(
	ctx context.Context,
	req contract.Ingest,
) (bool, error) {
	b, err := json.Marshal(req.Snapshot)
	if err != nil {
		return false, err
	}

	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var rowID int64

	err = tx.QueryRowContext(
		ctx,
		`INSERT INTO metric_snapshots(
            agent_id,sampled_at,payload
         )
         VALUES($1,$2,$3)
         ON CONFLICT(agent_id,sampled_at)
         DO NOTHING
         RETURNING id`,
		req.AgentID,
		req.Snapshot.Timestamp,
		string(b),
	).Scan(&rowID)

	if errors.Is(err, sql.ErrNoRows) {
		return false, tx.Commit()
	}

	if err != nil {
		return false, err
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE agents
         SET hostname=$2,
             last_seen=GREATEST(
                 COALESCE(last_seen,$3),$3
             )
         WHERE id=$1`,
		req.AgentID,
		req.Snapshot.Hostname,
		req.Snapshot.Timestamp,
	)

	if err != nil {
		return false, err
	}

	for _, n := range req.Snapshot.Network {
		_, err = tx.ExecContext(
			ctx,
			`INSERT INTO network_metrics(
                snapshot_id,
                interface,
                rx_bytes,
                tx_bytes,
                rx_rate,
                tx_rate
            )
            VALUES($1,$2,$3,$4,$5,$6)`,
			rowID,
			n.Interface,
			int64(n.RXBytes),
			int64(n.TXBytes),
			n.RXBytesPerSecond,
			n.TXBytesPerSecond,
		)

		if err != nil {
			return false, err
		}
	}

	return true, tx.Commit()
}

func (p *Postgres) List(
	ctx context.Context,
) ([]contract.Server, error) {
	rows, err := p.DB.QueryContext(
		ctx,
		`SELECT id,hostname,last_seen
         FROM agents
         ORDER BY id
         LIMIT 1000`,
	)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]contract.Server, 0)

	for rows.Next() {
		var x contract.Server
		var seen sql.NullTime

		if err = rows.Scan(
			&x.ID,
			&x.Hostname,
			&seen,
		); err != nil {
			return nil, err
		}

		if seen.Valid {
			x.LastSeen = &seen.Time
		}

		out = append(out, x)
	}

	return out, rows.Err()
}

func (p *Postgres) Latest(
	ctx context.Context,
	id string,
) (contract.Ingest, error) {
	var data []byte

	err := p.DB.QueryRowContext(
		ctx,
		`SELECT payload
         FROM metric_snapshots
         WHERE agent_id=$1
         ORDER BY sampled_at DESC,id DESC
         LIMIT 1`,
		id,
	).Scan(&data)

	if errors.Is(err, sql.ErrNoRows) {
		return contract.Ingest{}, ErrNotFound
	}

	if err != nil {
		return contract.Ingest{}, err
	}

	out := contract.Ingest{AgentID: id}

	err = json.Unmarshal(data, &out.Snapshot)
	return out, err
}

func (p *Postgres) History(
	ctx context.Context,
	id string,
	q contract.HistoryQuery,
) ([]contract.Ingest, error) {
	rows, err := p.DB.QueryContext(
		ctx,
		`SELECT payload
         FROM metric_snapshots
         WHERE agent_id=$1
           AND sampled_at >= $2
           AND sampled_at <= $3
         ORDER BY sampled_at DESC,id DESC
         LIMIT $4 OFFSET $5`,
		id,
		q.From,
		q.To,
		q.Limit,
		q.Offset,
	)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]contract.Ingest, 0)

	for rows.Next() {
		var data []byte

		if err = rows.Scan(&data); err != nil {
			return nil, err
		}

		v := contract.Ingest{AgentID: id}

		if err = json.Unmarshal(
			data,
			&v.Snapshot,
		); err != nil {
			return nil, err
		}

		out = append(out, v)
	}

	return out, rows.Err()
}
