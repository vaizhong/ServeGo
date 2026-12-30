package reminders

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"servego/internal/assets"
	"servego/internal/database"
	"servego/internal/secure"
	"servego/internal/vault"
)

func TestCalendarDatesRespectTimezoneAndLeapYear(t *testing.T) {
	location, _ := time.LoadLocation("Asia/Singapore")
	now := time.Date(2028, 2, 28, 17, 0, 0, 0, time.UTC) // Feb 29 in the configured timezone.
	s := assets.Server{ID: "a", Name: "a", Status: "active", Billing: assets.Billing{DueOn: "2028-03-01", ExpiresOn: "2028-03-01"}}
	events := Events([]assets.Server{s}, now, location)
	if len(events) != 1 || events[0].Days != 1 || events[0].Kind != "renewal" {
		t.Fatalf("unexpected dates: %+v", events)
	}
	s.Status = "archived"
	if len(Events([]assets.Server{s}, now, location)) != 0 {
		t.Fatal("archived asset reminded")
	}
	for days, want := range map[int]int{31: -1, 30: 30, 8: 30, 7: 7, 6: 7, 1: 1, 0: 0, -4: 0} {
		if Threshold(days) != want {
			t.Fatalf("threshold(%d)", days)
		}
	}
}

func TestDeliveriesPersistAcrossRestartAndRetryFailures(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cipher, _ := secure.NewVault(secure.Random(32))
	secrets := vault.Service{DB: db, Cipher: cipher}
	store := assets.Store{DB: db}
	server, err := store.Save(ctx, assets.Server{Name: "node", Status: "active", SSHPort: 22, Billing: assets.Billing{Currency: "USD", AmountMinor: 1000, Period: "monthly", DueOn: "2027-01-07"}}, true)
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	var fail atomic.Bool
	receiver := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if fail.Load() {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(204)
	}))
	defer receiver.Close()
	service := func() *Service {
		client := receiver.Client()
		transport := client.Transport
		client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			copy := r.Clone(r.Context())
			u := *r.URL
			target, _ := url.Parse(receiver.URL)
			u.Host = target.Host
			copy.URL = &u
			return transport.RoundTrip(copy)
		})
		return &Service{DB: db, Assets: store, Vault: secrets, Location: time.UTC, Client: client}
	}
	s := service()
	if err = s.SaveConfig(ctx, Config{Enabled: true, WebhookURL: "https://notify.example.test/hook"}); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	if err = s.RunOnce(ctx, now); err != nil {
		t.Fatal(err)
	}
	if err = service().RunOnce(ctx, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatal("successful delivery was repeated after restart")
	}
	// A new renewal cycle has its own delivery key, and a failed response is not success.
	server.Billing.DueOn = "2027-02-07"
	if _, err = store.Save(ctx, server, false); err != nil {
		t.Fatal(err)
	}
	fail.Store(true)
	now = time.Date(2027, 2, 1, 12, 0, 0, 0, time.UTC)
	for _, offset := range []time.Duration{0, time.Minute, 5 * time.Minute, 10 * time.Minute, 15 * time.Minute} {
		if err = service().RunOnce(ctx, now.Add(offset)); err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != 4 {
		t.Fatalf("wanted 1 success plus 3 attempts, got %d", calls.Load())
	}
	logs, err := s.Deliveries(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if logs[0].Status != "failed" || logs[0].Attempts != 3 || logs[0].SentAt != 0 {
		t.Fatalf("failure recorded incorrectly: %+v", logs[0])
	}
}
