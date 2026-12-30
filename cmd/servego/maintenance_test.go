package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"servego/internal/assets"
	"servego/internal/database"
	"servego/internal/identity"
	"servego/internal/secure"
	"servego/internal/vault"
)

func TestOfflineRotationKeepsSourceAndReencryptsAllSecrets(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := database.Open(filepath.Join(root, "source.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	oldKey := secure.Random(32)
	old, _ := secure.NewVault(oldKey)
	if err = database.VerifyKey(db, old.ID); err != nil {
		t.Fatal(err)
	}
	owner := identity.Service{DB: db}
	setup, err := owner.IssueSetupToken(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = owner.Setup(ctx, setup, "owner", "a long rotation password"); err != nil {
		t.Fatal(err)
	}
	store := assets.Store{DB: db}
	server, err := store.Save(ctx, assets.Server{Name: "rotation fixture", Status: "active", SSHPort: 22, Billing: assets.Billing{Currency: "USD", Period: "monthly"}}, true)
	if err != nil {
		t.Fatal(err)
	}
	secrets := vault.Service{DB: db, Cipher: old}
	credential, err := secrets.Save(ctx, vault.Credential{ServerID: server.ID, Title: "password", Kind: "password"}, "rotation-secret", true)
	if err != nil {
		t.Fatal(err)
	}
	if err = secrets.SetSetting(ctx, "notifications", "private webhook token"); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "rotated")
	if err = rotateKey(ctx, db, old, out, -1); err != nil {
		t.Fatal(err)
	}
	if err = rotateKey(ctx, db, old, out, -1); err == nil {
		t.Fatal("existing output overwritten")
	}
	key, err := os.ReadFile(filepath.Join(out, "secrets", "master.key"))
	if err != nil {
		t.Fatal(err)
	}
	next, _ := secure.NewVault(key)
	if old.ID == next.ID {
		t.Fatal("same rotation key")
	}
	target, err := database.Open(filepath.Join(out, "data", "servego.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	if err = database.VerifyKey(target, next.ID); err != nil {
		t.Fatal(err)
	}
	if err = database.VerifyKey(target, old.ID); err == nil {
		t.Fatal("old key accepted on new copy")
	}
	rotated := vault.Service{DB: target, Cipher: next}
	if value, err := rotated.Reveal(ctx, credential.ID); err != nil || value != "rotation-secret" {
		t.Fatal("rotated credential unreadable:", err)
	}
	if value, err := rotated.Setting(ctx, "notifications"); err != nil || value != "private webhook token" {
		t.Fatal("rotated setting unreadable:", err)
	}
	var sessions int
	if err = target.QueryRow("SELECT count(*) FROM sessions").Scan(&sessions); err != nil || sessions != 0 {
		t.Fatal("old sessions retained")
	}
	if value, err := secrets.Reveal(ctx, credential.ID); err != nil || value != "rotation-secret" {
		t.Fatal("original changed:", err)
	}
	if err = database.VerifyKey(db, old.ID); err != nil {
		t.Fatal(err)
	}
	// An invalid ciphertext aborts the whole rotation, including the key ID update.
	if _, err = db.Exec("UPDATE settings SET ciphertext=X'00' WHERE key='notifications'"); err != nil {
		t.Fatal(err)
	}
	if err = secrets.Rotate(ctx, next); err == nil {
		t.Fatal("damaged ciphertext accepted")
	}
	if err = database.VerifyKey(db, old.ID); err != nil {
		t.Fatal("partial rotation committed:", err)
	}
	if value, err := secrets.Reveal(ctx, credential.ID); err != nil || value != "rotation-secret" {
		t.Fatal("credential changed after rollback:", err)
	}
}
