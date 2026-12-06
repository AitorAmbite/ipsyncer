package store

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
)

var ErrConflict = errors.New("configuration conflict")
var ErrProtection = errors.New("configuration protection unavailable")

type CloudflareConfig struct {
	Version    int64             `json:"version"`
	Kind       string            `json:"token_kind"`
	Account    string            `json:"account_id"`
	Zones      []cloudflare.Zone `json:"zones"`
	Validation cloudflare.Result `json:"validation"`
	Ciphertext []byte            `json:"-"`
	Nonce      []byte            `json:"-"`
}

func LoadCloudflare(ctx context.Context, db queryReader) (CloudflareConfig, error) {
	var c CloudflareConfig
	var zones, validation string
	err := db.QueryRowContext(ctx, "SELECT version,token_kind,account_id,ciphertext,nonce,zones_json,validation_json FROM cloudflare_config WHERE id=1").Scan(&c.Version, &c.Kind, &c.Account, &c.Ciphertext, &c.Nonce, &zones, &validation)
	if err != nil {
		return c, err
	}
	if err = json.Unmarshal([]byte(zones), &c.Zones); err != nil {
		return c, err
	}
	err = json.Unmarshal([]byte(validation), &c.Validation)
	return c, err
}
func aead(key []byte) (cipher.AEAD, error) {
	b, e := aes.NewCipher(key)
	if e != nil {
		return nil, ErrProtection
	}
	return cipher.NewGCM(b)
}
func (c CloudflareConfig) Token(key []byte) (string, error) {
	a, e := aead(key)
	if e != nil || len(c.Nonce) != a.NonceSize() {
		return "", ErrProtection
	}
	v, e := a.Open(nil, c.Nonce, c.Ciphertext, []byte("ipsyncer/cloudflare/1/v1"))
	if e != nil {
		return "", ErrProtection
	}
	return string(v), nil
}
func SaveCloudflare(ctx context.Context, db *sql.DB, key []byte, cred cloudflare.Credential, zones []cloudflare.Zone, r cloudflare.Result, version int64) error {
	if !r.Savable() {
		return ErrProtection
	}
	a, e := aead(key)
	if e != nil {
		return e
	}
	nonce := make([]byte, a.NonceSize())
	if _, e = rand.Read(nonce); e != nil {
		return e
	}
	encrypted := a.Seal(nil, nonce, []byte(cred.Token), []byte("ipsyncer/cloudflare/1/v1"))
	zs, e := json.Marshal(zones)
	if e != nil {
		return e
	}
	r.Scope = "stored"
	r.Version = version + 1
	rs, e := json.Marshal(r)
	if e != nil {
		return e
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var result sql.Result
	if version == 0 {
		result, e = tx.ExecContext(ctx, "INSERT INTO cloudflare_config VALUES(1,1,?,?,?,?,1,?,?) ON CONFLICT(id) DO NOTHING", cred.Kind, cred.Account, encrypted, nonce, string(zs), string(rs))
	} else {
		result, e = tx.ExecContext(ctx, "UPDATE cloudflare_config SET version=version+1,token_kind=?,account_id=?,ciphertext=?,nonce=?,zones_json=?,validation_json=? WHERE id=1 AND version=?", cred.Kind, cred.Account, encrypted, nonce, string(zs), string(rs), version)
	}
	if e != nil {
		return e
	}
	n, e := result.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return ErrConflict
	}
	_, e = tx.ExecContext(ctx, `UPDATE sync_targets SET invalid_reason='zone_out_of_scope'
 WHERE invalid_reason<>'zone_out_of_scope' AND NOT EXISTS(SELECT 1 FROM json_each(?) WHERE json_extract(value,'$.id')=sync_targets.zone_id)`, string(zs))
	if e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, "UPDATE sync_collection SET revision=revision+1 WHERE id=1"); e != nil {
		return e
	}

	return tx.Commit()
}
func UpdateCloudflareValidation(ctx context.Context, db *sql.DB, r cloudflare.Result, version int64) error {
	r.Scope = "stored"
	r.Version = version + 1
	raw, e := json.Marshal(r)
	if e != nil {
		return e
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	updated, e := changed(tx.ExecContext(ctx, "UPDATE cloudflare_config SET version=version+1,validation_json=? WHERE id=1 AND version=?", string(raw), version))
	if e != nil {
		return e
	}
	if !updated {
		return ErrConflict
	}
	if _, e = tx.ExecContext(ctx, "UPDATE sync_result SET cloudflare_version=? WHERE id=1 AND cloudflare_version=?", version+1, version); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE sync_target_results SET cloudflare_version=CASE WHEN cloudflare_version=? THEN ? ELSE cloudflare_version END,periodic_cloudflare_version=CASE WHEN periodic_cloudflare_version=? THEN ? ELSE periodic_cloudflare_version END`, version, version+1, version, version+1); e != nil {
		return e
	}
	return tx.Commit()
}
