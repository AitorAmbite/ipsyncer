CREATE TABLE IF NOT EXISTS cloudflare_config (
 id INTEGER PRIMARY KEY CHECK(id=1), version INTEGER NOT NULL,
 token_kind TEXT NOT NULL, account_id TEXT NOT NULL,
 ciphertext BLOB NOT NULL, nonce BLOB NOT NULL, encryption_version INTEGER NOT NULL CHECK(encryption_version=1),
 zones_json TEXT NOT NULL, validation_json TEXT NOT NULL
);
