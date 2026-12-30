package identity

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"servego/internal/database"
)

func TestSessionExpiryAndPasswordChangeRevokeAccess(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "identity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := Service{DB: db}
	setup, err := s.IssueSetupToken(ctx)
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.Setup(ctx, setup, "owner", "long administrator password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Login(ctx, "192.0.2.1", "", "long administrator password"); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("empty username accepted")
	}
	session, err := s.Session(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Reauthenticate(ctx, session, "long administrator password"); err != nil {
		t.Fatal(err)
	}
	session, err = s.Session(ctx, token)
	if err != nil || session.VerifiedUntil <= time.Now().Unix() {
		t.Fatal("verification window not saved")
	}
	if _, err = db.Exec("UPDATE sessions SET last_seen=?", time.Now().Unix()-1801); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Session(ctx, token); err == nil {
		t.Fatal("idle session accepted")
	}
	token, err = s.Login(ctx, "192.0.2.1", "owner", "long administrator password")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ChangePassword(ctx, "different long password"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Session(ctx, token); err == nil {
		t.Fatal("session survived password change")
	}
	if _, err = s.Login(ctx, "192.0.2.1", "owner", "different long password"); err != nil {
		t.Fatal(err)
	}
}

func TestFailedAttemptsAreLimited(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "identity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := Service{DB: db}
	setup, err := s.IssueSetupToken(ctx)
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.Setup(ctx, setup, "owner", "long administrator password")
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if _, err = s.Login(ctx, "192.0.2.1", "owner", "incorrect"); !errors.Is(err, ErrUnauthorized) {
			t.Fatal(err)
		}
	}
	// The limiter persists across service restarts, without blocking a different device.
	s = Service{DB: db}
	if _, err = s.Login(ctx, "192.0.2.1", "owner", "long administrator password"); !errors.Is(err, ErrBlocked) {
		t.Fatal("login limit not enforced")
	}
	if _, err = s.Login(ctx, "192.0.2.2", "owner", "long administrator password"); err != nil {
		t.Fatal("another device blocked:", err)
	}
	session, err := s.Session(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Reauthenticate(ctx, session, "long administrator password"); err != nil {
		t.Fatal("login attacks blocked sensitive operations:", err)
	}
	for range 5 {
		if err = s.Reauthenticate(ctx, session, "wrong"); !errors.Is(err, ErrUnauthorized) {
			t.Fatal(err)
		}
	}
	if err = s.Reauthenticate(ctx, session, "long administrator password"); !errors.Is(err, ErrBlocked) {
		t.Fatal("reauthentication limit not enforced")
	}
	if _, err = db.Exec("UPDATE auth_attempts SET last_attempt=?,blocked_until=?", time.Now().Unix()-301, time.Now().Unix()-1); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Login(ctx, "192.0.2.1", "owner", "long administrator password"); err != nil {
		t.Fatal("expired block persisted:", err)
	}
}

func TestBootstrapRequiresSingleUseLocalToken(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "bootstrap.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := Service{DB: db}
	if _, err = s.Setup(ctx, "", "owner", "long administrator password"); !errors.Is(err, ErrSetupToken) {
		t.Fatal("setup without local token:", err)
	}
	first, err := s.IssueSetupToken(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.IssueSetupToken(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Setup(ctx, first, "owner", "long administrator password"); !errors.Is(err, ErrSetupToken) {
		t.Fatal("rotated token accepted")
	}
	if _, err = s.Setup(ctx, second, "owner", "long administrator password"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.IssueSetupToken(ctx); err == nil {
		t.Fatal("bootstrap reopened")
	}
	if _, err = s.Setup(ctx, second, "attacker", "long administrator password"); err == nil {
		t.Fatal("token reused")
	}
	var count int
	if err = db.QueryRow("SELECT count(*) FROM app_meta WHERE key='setup_token'").Scan(&count); err != nil || count != 0 {
		t.Fatal("used token remained")
	}
}
