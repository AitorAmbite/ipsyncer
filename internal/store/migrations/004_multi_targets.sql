CREATE TABLE IF NOT EXISTS schema_versions (version INTEGER PRIMARY KEY);
CREATE TABLE IF NOT EXISTS sync_targets (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 zone_id TEXT NOT NULL, record_id TEXT NOT NULL, record_name TEXT NOT NULL,
 invalid_reason TEXT NOT NULL DEFAULT '' CHECK(invalid_reason IN ('','zone_out_of_scope','record_unavailable')),
 UNIQUE(zone_id,record_id)
);
CREATE TABLE IF NOT EXISTS sync_collection (
 id INTEGER PRIMARY KEY CHECK(id=1), revision INTEGER NOT NULL DEFAULT 0,
 cycle_id INTEGER NOT NULL DEFAULT 0, last_periodic_cycle_id INTEGER NOT NULL DEFAULT 0,
 kind TEXT NOT NULL DEFAULT 'periodic' CHECK(kind IN ('periodic','manual')),
 status TEXT NOT NULL DEFAULT 'completed' CHECK(status IN ('running','completed','interrupted')),
 started_at TEXT NOT NULL DEFAULT '', finished_at TEXT NOT NULL DEFAULT '',
 target_count INTEGER NOT NULL DEFAULT 0, completed_count INTEGER NOT NULL DEFAULT 0, error_count INTEGER NOT NULL DEFAULT 0
);
INSERT INTO sync_collection(id) VALUES(1) ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS sync_target_results (
 target_id INTEGER PRIMARY KEY,
 cloudflare_version INTEGER NOT NULL, cycle_id INTEGER NOT NULL,
 checked_at TEXT NOT NULL, public_ip TEXT NOT NULL,
 status TEXT NOT NULL CHECK(status IN ('unchanged','updated','error')), reason TEXT NOT NULL,
 periodic_cycle_id INTEGER NOT NULL DEFAULT 0, periodic_status TEXT NOT NULL DEFAULT '',
 periodic_cloudflare_version INTEGER NOT NULL DEFAULT 0
);
