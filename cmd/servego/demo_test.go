package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"

	"servego/internal/database"
	"servego/internal/reminders"
	"servego/internal/secure"
)

func TestDemoIsolation(t *testing.T) {
	db, err := database.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := secure.NewVault(secure.Random(32))
	if err != nil {
		t.Fatal(err)
	}
	api := newAPI(db, key, time.UTC, "http://127.0.0.1:18881")
	api.Demo = true
	now := time.Date(2028, 2, 27, 20, 0, 0, 0, time.UTC)
	if err := seedDemo(t.Context(), api.Assets, now); err != nil {
		t.Fatal(err)
	}
	nodes, err := api.Assets.List(t.Context())
	if err != nil || len(nodes) != 7 {
		t.Fatalf("assets: got %d, %v", len(nodes), err)
	}
	events := reminders.Events(nodes, now, api.Location)
	if len(events) < 2 || events[0].Days != -2 || events[1].DueOn != "2028-02-29" {
		t.Fatalf("unexpected demo dates: %v", events)
	}
	if payments, err := api.Assets.Payments(t.Context(), ""); err != nil || len(payments) != 5 {
		t.Fatalf("payments: got %d, %v", len(payments), err)
	}
	other, err := database.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	var count int
	if err := other.QueryRow("SELECT count(*) FROM servers").Scan(&count); err != nil || count != 0 {
		t.Fatalf("independent demo: got %d, %v", count, err)
	}
	token, err := api.Identity.IssueSetupToken(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	sessionID, err := api.Identity.Setup(t.Context(), token, "demo", "example demo password")
	if err != nil {
		t.Fatal(err)
	}
	session, err := api.Identity.Session(t.Context(), sessionID)
	if err != nil {
		t.Fatal(err)
	}
	if err = api.Identity.Reauthenticate(t.Context(), session, "example demo password"); err != nil {
		t.Fatal(err)
	}
	handler := api.Handler(fstest.MapFS{})
	for _, path := range []string{"password", "backups/export", "settings/notifications/test", "servers/" + nodes[0].ID + "/credentials"} {
		req := httptest.NewRequest("POST", "/api/"+path, bytes.NewBufferString("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", api.Origin)
		req.Header.Set("X-CSRF-Token", session.CSRF)
		req.AddCookie(&http.Cookie{Name: "servego-demo", Value: sessionID})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != 403 {
			t.Errorf("%s: got %d, wanted 403", path, rec.Code)
		}
	}
}
