package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"servego/internal/assets"
	"servego/internal/backup"
	"servego/internal/database"
	"servego/internal/identity"
	"servego/internal/reminders"
	"servego/internal/secure"
	"servego/internal/vault"
)

func TestPersonalManagementLifecycle(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := database.Open(filepath.Join(root, "source.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cipher, _ := secure.NewVault(secure.Random(32))
	if err = database.VerifyKey(db, cipher.ID); err != nil {
		t.Fatal(err)
	}
	store := assets.Store{DB: db}
	secrets := vault.Service{DB: db, Cipher: cipher}
	api := &API{DB: db, Assets: store, Identity: &identity.Service{DB: db}, Vault: secrets, Location: time.UTC, Origin: "http://localhost", Reminders: &reminders.Service{DB: db, Assets: store, Vault: secrets, Location: time.UTC, Client: http.DefaultClient}}
	setupToken, err := api.Identity.IssueSetupToken(ctx)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(api.Handler(fstest.MapFS{"index.html": {Data: []byte("app")}}))
	defer server.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	csrf := ""
	call := func(method, path string, value any, want int, origin string) []byte {
		t.Helper()
		body, _ := json.Marshal(value)
		req, _ := http.NewRequest(method, server.URL+"/api"+path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		req.Header.Set("X-CSRF-Token", csrf)
		response, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		data, _ := io.ReadAll(response.Body)
		if response.StatusCode != want {
			t.Fatalf("%s %s: wanted %d, got %d: %s", method, path, want, response.StatusCode, data)
		}
		if response.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("sensitive API response cacheable")
		}
		return data
	}
	call("GET", "/servers", nil, 401, api.Origin)
	call("POST", "/setup", map[string]string{"username": "admin", "password": "correct horse battery staple"}, 403, "https://evil.example")
	call("POST", "/setup", map[string]string{"username": "admin", "password": "correct horse battery staple"}, 400, api.Origin)
	call("POST", "/setup", map[string]string{"username": "admin", "password": "correct horse battery staple", "setup_token": setupToken}, 201, api.Origin)
	var status struct {
		CSRF string `json:"csrf"`
	}
	if err = json.Unmarshal(call("GET", "/status", nil, 200, api.Origin), &status); err != nil {
		t.Fatal(err)
	}
	csrf = status.CSRF
	input := assets.Server{Name: "Singapore", Provider: "Example", Status: "active", SSHHost: "2001:db8::1", SSHPort: 22, SSHUser: "ops", Addresses: []assets.Address{{Label: "public", Value: "2001:db8::1"}}, Billing: assets.Billing{Currency: "JPY", AmountMinor: 12000, Period: "yearly", DueOn: "2027-01-31"}}
	var node assets.Server
	if err = json.Unmarshal(call("POST", "/servers", input, 201, api.Origin), &node); err != nil {
		t.Fatal(err)
	}
	csrfSaved := csrf
	csrf = "invalid"
	call("PUT", "/servers/"+node.ID, input, 403, api.Origin)
	csrf = csrfSaved
	credentialBody := map[string]string{"title": "ops password", "kind": "password", "secret": "test-private-secret"}
	call("POST", "/servers/"+node.ID+"/credentials", credentialBody, 428, api.Origin)
	call("POST", "/reauth", map[string]string{"password": "wrong"}, 401, api.Origin)
	call("POST", "/reauth", map[string]string{"password": "correct horse battery staple"}, 200, api.Origin)
	var credential vault.Credential
	if err = json.Unmarshal(call("POST", "/servers/"+node.ID+"/credentials", credentialBody, 200, api.Origin), &credential); err != nil {
		t.Fatal(err)
	}
	if data := call("GET", "/servers/"+node.ID+"/credentials", nil, 200, api.Origin); bytes.Contains(data, []byte("test-private-secret")) || bytes.Contains(data, []byte("ciphertext")) {
		t.Fatal("list exposed secret material")
	}
	var stored []byte
	if err = db.QueryRow("SELECT ciphertext FROM credentials WHERE id=?", credential.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(stored, []byte("test-private-secret")) {
		t.Fatal("plaintext persisted")
	}
	call("POST", "/credentials/"+credential.ID+"/reveal", nil, 200, api.Origin)
	charge := map[string]any{"amount_minor": 12000, "currency": "JPY", "paid_on": "2026-12-09", "next_due_on": "2028-01-31", "expires_on": "2028-02-01", "note": "annual"}
	call("POST", "/servers/"+node.ID+"/payments", charge, 201, api.Origin)
	charge["next_due_on"] = "2029-01-31"
	call("POST", "/servers/"+node.ID+"/payments", charge, 409, api.Origin)
	updated, err := store.Get(ctx, node.ID)
	if err != nil || updated.Billing.DueOn != "2028-01-31" {
		t.Fatalf("renewal not updated: %v", err)
	}
	backupBody := call("POST", "/backups/export", map[string]string{"password": "separate backup password"}, 200, api.Origin)
	if _, err = backup.Decode(backupBody, "wrong backup password"); err == nil {
		t.Fatal("wrong backup password accepted")
	}
	payload, err := backup.Decode(backupBody, "separate backup password")
	if err != nil {
		t.Fatal(err)
	}
	restoredPath := filepath.Join(root, "restore", "servego.db")
	if err = backup.Restore(payload, restoredPath, "wrong-key"); err == nil {
		t.Fatal("wrong credential key accepted")
	}
	if err = backup.Restore(payload, restoredPath, cipher.ID); err != nil {
		t.Fatal(err)
	}
	if err = backup.Restore(payload, restoredPath, cipher.ID); err == nil {
		t.Fatal("existing database overwritten")
	}
	restored, err := database.Open(restoredPath)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	value, err := (vault.Service{DB: restored, Cipher: cipher}).Reveal(ctx, credential.ID)
	if err != nil || value != "test-private-secret" {
		t.Fatalf("restored credential: %v", err)
	}
	var sessions int
	if err = restored.QueryRow("SELECT count(*) FROM sessions").Scan(&sessions); err != nil || sessions != 0 {
		t.Fatal("restored session remained active")
	}
	paid, err := (assets.Store{DB: restored}).Payments(ctx, node.ID)
	if err != nil || len(paid) != 1 || paid[0].AmountMinor != 12000 {
		t.Fatalf("payment was not restored: %v", err)
	}
	call("POST", "/logout", nil, 200, api.Origin)
	call("POST", "/credentials/"+credential.ID+"/reveal", nil, 401, api.Origin)
}
