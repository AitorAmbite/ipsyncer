CREATE TABLE IF NOT EXISTS sync_config (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    interval_minutes INTEGER NOT NULL CHECK (interval_minutes BETWEEN 1 AND 153722867),
    zone_id TEXT,
    record_id TEXT,
    record_name TEXT,
    target_invalid_reason TEXT NOT NULL DEFAULT '' CHECK (target_invalid_reason IN ('', 'zone_out_of_scope', 'record_unavailable')),
    schedule_revision INTEGER NOT NULL DEFAULT 0,
    target_revision INTEGER NOT NULL DEFAULT 0,
    CHECK (
        (zone_id IS NULL AND record_id IS NULL AND record_name IS NULL AND target_invalid_reason = '')
        OR (zone_id IS NOT NULL AND record_id IS NOT NULL AND record_name IS NOT NULL)
    )
);

INSERT INTO sync_config (id, interval_minutes) VALUES (1, 5) ON CONFLICT(id) DO NOTHING;

CREATE TABLE IF NOT EXISTS sync_result (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    target_revision INTEGER NOT NULL,
    cloudflare_version INTEGER NOT NULL,
    checked_at TEXT NOT NULL,
    public_ip TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('unchanged', 'updated', 'error')),
    reason TEXT NOT NULL
);
