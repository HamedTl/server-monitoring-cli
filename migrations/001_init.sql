CREATE TABLE IF NOT EXISTS agents (
    id TEXT PRIMARY KEY,
    token_hash TEXT NOT NULL,
    hostname TEXT NOT NULL DEFAULT '',
    last_seen TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS metric_snapshots (
    id BIGSERIAL PRIMARY KEY,

    agent_id TEXT NOT NULL
        REFERENCES agents(id)
        ON DELETE CASCADE,

    sampled_at TIMESTAMPTZ NOT NULL,

    payload JSONB NOT NULL,

    UNIQUE(agent_id, sampled_at)
);

CREATE INDEX IF NOT EXISTS idx_metric_snapshots_agent_time
    ON metric_snapshots (
        agent_id,
        sampled_at DESC,
        id DESC
    );

CREATE TABLE IF NOT EXISTS network_metrics (
    snapshot_id BIGINT NOT NULL
        REFERENCES metric_snapshots(id)
        ON DELETE CASCADE,

    interface TEXT NOT NULL,

    rx_bytes BIGINT NOT NULL,
    tx_bytes BIGINT NOT NULL,

    rx_rate DOUBLE PRECISION NOT NULL,
    tx_rate DOUBLE PRECISION NOT NULL,

    PRIMARY KEY (snapshot_id, interface)
);