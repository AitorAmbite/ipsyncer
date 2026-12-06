package store

import (
	"bytes"
	"context"
	"errors"
	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"path/filepath"
	"testing"
)

func TestCloudflareEncryptionAndConflict(t *testing.T) {
	ctx := context.Background()
	db, e := Open(ctx, filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	key := bytes.Repeat([]byte{9}, 32)
	cred := cloudflare.Credential{Token: "secret-test", Kind: "user"}
	r := cloudflare.Result{Status: "saved_with_warning"}
	zs := []cloudflare.Zone{{ID: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Name: "zone"}}
	if e = SaveCloudflare(ctx, db, key, cred, zs, r, 0); e != nil {
		t.Fatal(e)
	}
	a, e := LoadCloudflare(ctx, db)
	if e != nil {
		t.Fatal(e)
	}
	token, e := a.Token(key)
	if e != nil || token != cred.Token || bytes.Contains(a.Ciphertext, []byte(cred.Token)) {
		t.Fatal("encryption failed")
	}
	if _, e = a.Token(bytes.Repeat([]byte{8}, 32)); !errors.Is(e, ErrProtection) {
		t.Fatal("wrong key accepted")
	}
	if e = SaveCloudflare(ctx, db, key, cred, zs, r, 0); !errors.Is(e, ErrConflict) {
		t.Fatal("stale insert accepted")
	}
	if e = SaveCloudflare(ctx, db, key, cred, zs, r, 1); e != nil {
		t.Fatal(e)
	}
	b, e := LoadCloudflare(ctx, db)
	if e != nil {
		t.Fatal(e)
	}
	if b.Version != 2 || bytes.Equal(a.Nonce, b.Nonce) {
		t.Fatal("version/nonce not renewed")
	}
	if e = UpdateCloudflareValidation(ctx, db, cloudflare.Result{Status: "invalid"}, 1); !errors.Is(e, ErrConflict) {
		t.Fatal("stale validation accepted")
	}
	if e = UpdateCloudflareValidation(ctx, db, cloudflare.Result{Status: "invalid"}, 2); e != nil {
		t.Fatal(e)
	}
	b, _ = LoadCloudflare(ctx, db)
	if b.Validation.Status != "invalid" || b.Version != 3 {
		t.Fatal("validation not updated")
	}
	if v, e := b.Token(key); e != nil || v != cred.Token {
		t.Fatal("revalidation lost token")
	}
	if e = migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	if e = SaveCloudflare(ctx, db, key, cred, zs, cloudflare.Result{Status: "incomplete"}, 3); !errors.Is(e, ErrProtection) {
		t.Fatal("incomplete candidate saved")
	}
}
