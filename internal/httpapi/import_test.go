package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"

	"servego/internal/assets"
	"servego/internal/database"
	"servego/internal/identity"
)

func TestInventoryImportBoundary(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	auth := &identity.Service{DB: db}
	code, err := auth.IssueSetupToken(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	token, err := auth.Setup(t.Context(), code, "admin", "example test password")
	if err != nil {
		t.Fatal(err)
	}
	session, err := auth.Session(t.Context(), token)
	if err != nil {
		t.Fatal(err)
	}
	api := &API{DB: db, Assets: assets.Store{DB: db}, Identity: auth, Origin: "https://servego.example", SecureCookie: true}
	handler := api.Handler(fstest.MapFS{})
	post := func(input any, cookie, csrf string, want int) string {
		t.Helper()
		body, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/api/servers/import", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", api.Origin)
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: api.cookieName(), Value: cookie})
		}
		req.Header.Set("X-CSRF-Token", csrf)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("got %d, want %d: %s", rec.Code, want, rec.Body)
		}
		return rec.Body.String()
	}
	post(nil, "", "", 401)
	post(nil, token, "", 403)
	post(map[string]any{"rows": []inventoryRow{}}, token, session.CSRF, 400)
	post(map[string]any{"rows": make([]inventoryRow, 101)}, token, session.CSRF, 400)
	for _, field := range []string{"secret", "ssh_user", "notes", "id", "credentials"} {
		post(map[string]any{"rows": []any{map[string]string{field: "excluded"}}}, token, session.CSRF, 400)
	}
	row := inventoryRow{
		Name: "edge", Status: "active", SSHPort: 2222, IPs: []string{"192.0.2.5", "2001:db8::5"},
		Billing: assets.Billing{Currency: "USD", AmountMinor: 299, Period: "monthly"},
	}
	input := map[string]any{"rows": []inventoryRow{row}}
	post(input, token, session.CSRF, 200)
	input["commit"] = true
	post(input, token, session.CSRF, 201)
	var replay struct {
		Imported int                  `json:"imported"`
		Issues   []assets.ImportIssue `json:"issues"`
	}
	if err = json.Unmarshal([]byte(post(input, token, session.CSRF, 200)), &replay); err != nil || replay.Imported != 0 || len(replay.Issues) != 1 {
		t.Fatalf("replay response: %+v, %v", replay, err)
	}
	servers, err := api.Assets.List(t.Context())
	if err != nil || len(servers) != 1 || len(servers[0].Addresses) != 2 || servers[0].SSHPort != 2222 {
		t.Fatalf("saved inventory: %+v, %v", servers, err)
	}
}
