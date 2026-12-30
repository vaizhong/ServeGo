package reminders

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"sync"
	"time"

	"servego/internal/assets"
	"servego/internal/vault"
)

type Event struct {
	ServerID    string `json:"server_id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	DueOn       string `json:"due_on"`
	Days        int    `json:"days"`
	AutoRenew   bool   `json:"auto_renew"`
	Currency    string `json:"currency"`
	AmountMinor int64  `json:"amount_minor"`
}
type Config struct {
	Enabled    bool   `json:"enabled"`
	WebhookURL string `json:"webhook_url"`
}
type Delivery struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	DueOn     string `json:"due_on"`
	Kind      string `json:"kind"`
	Status    string `json:"status"`
	Attempts  int    `json:"attempts"`
	LastError string `json:"last_error"`
	SentAt    int64  `json:"sent_at"`
}
type Service struct {
	DB       *sql.DB
	Assets   assets.Store
	Vault    vault.Service
	Location *time.Location
	Client   *http.Client
	mu       sync.Mutex
}

func Events(servers []assets.Server, now time.Time, location *time.Location) []Event {
	date := now.In(location).Format("2006-01-02")
	today, _ := time.Parse("2006-01-02", date)
	events := []Event{}
	for _, s := range servers {
		if s.Status != "active" {
			continue
		}
		dates := []struct{ kind, date string }{{"payment", s.Billing.DueOn}, {"expiry", s.Billing.ExpiresOn}}
		if s.Billing.DueOn != "" && s.Billing.DueOn == s.Billing.ExpiresOn {
			dates = []struct{ kind, date string }{{"renewal", s.Billing.DueOn}}
		}
		for _, d := range dates {
			if d.date == "" {
				continue
			}
			due, err := time.Parse("2006-01-02", d.date)
			if err != nil {
				continue
			}
			days := int(due.Sub(today) / (24 * time.Hour))
			events = append(events, Event{s.ID, s.Name, d.kind, d.date, days, s.Billing.AutoRenew, s.Billing.Currency, s.Billing.AmountMinor})
		}
	}
	sort.Slice(events, func(i, j int) bool {
		if events[i].DueOn == events[j].DueOn {
			return events[i].Name < events[j].Name
		}
		return events[i].DueOn < events[j].DueOn
	})
	return events
}

func Threshold(days int) int {
	if days <= 0 {
		return 0
	}
	if days <= 1 {
		return 1
	}
	if days <= 7 {
		return 7
	}
	if days <= 30 {
		return 30
	}
	return -1
}

func (s *Service) Config(ctx context.Context) (Config, error) {
	var cfg Config
	value, err := s.Vault.Setting(ctx, "notifications")
	if err != nil {
		return cfg, err
	}
	if value == "" {
		return cfg, nil
	}
	err = json.Unmarshal([]byte(value), &cfg)
	return cfg, err
}

func (s *Service) SaveConfig(ctx context.Context, cfg Config) error {
	if cfg.WebhookURL != "" {
		if err := validateWebhook(cfg.WebhookURL); err != nil {
			return err
		}
	}
	if cfg.Enabled && cfg.WebhookURL == "" {
		return errors.New("请先配置 Webhook 地址")
	}
	value, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return s.Vault.SetSetting(ctx, "notifications", string(value))
}

func (s *Service) Send(ctx context.Context, cfg Config, event Event) error {
	if err := validateWebhook(cfg.WebhookURL); err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"source": "servego", "event": "server.renewal", "data": event})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.WebhookURL, bytes.NewReader(body))
	if err != nil {
		return errors.New("无法创建通知请求")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "ServeGo")
	resp, err := s.Client.Do(req)
	if err != nil {
		return errors.New("通知发送失败，请检查地址、网络或证书")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("通知服务返回 HTTP %d", resp.StatusCode)
	}
	return nil
}

func (s *Service) RunOnce(ctx context.Context, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, err := s.Config(ctx)
	if err != nil {
		return err
	}
	if !cfg.Enabled {
		return nil
	}
	servers, err := s.Assets.List(ctx)
	if err != nil {
		return err
	}
	for _, event := range Events(servers, now, s.Location) {
		threshold := Threshold(event.Days)
		if threshold < 0 {
			continue
		}
		_, err = s.DB.ExecContext(ctx, "INSERT OR IGNORE INTO deliveries(server_id,event_kind,due_on,threshold,channel,status) VALUES(?,?,?,?,'webhook','pending')", event.ServerID, event.Kind, event.DueOn, threshold)
		if err != nil {
			return err
		}
		var id, attempted int64
		var status string
		var attempts int
		if err = s.DB.QueryRowContext(ctx, "SELECT id,status,attempts,attempted_at FROM deliveries WHERE server_id=? AND event_kind=? AND due_on=? AND threshold=? AND channel='webhook'", event.ServerID, event.Kind, event.DueOn, threshold).Scan(&id, &status, &attempts, &attempted); err != nil {
			return err
		}
		if status == "sent" || attempts >= 3 || attempted > now.Unix()-300 {
			continue
		}
		// Mark the attempt before network I/O; a restart retains the retry budget.
		if _, err = s.DB.ExecContext(ctx, "UPDATE deliveries SET attempts=attempts+1,attempted_at=? WHERE id=?", now.Unix(), id); err != nil {
			return err
		}
		status = "sent"
		message := ""
		sentAt := now.Unix()
		if err = s.Send(ctx, cfg, event); err != nil {
			status = "failed"
			message = err.Error()
			sentAt = 0
		}
		if _, err = s.DB.ExecContext(ctx, "UPDATE deliveries SET status=?,last_error=?,sent_at=? WHERE id=?", status, message, sentAt, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		if err := s.RunOnce(ctx, time.Now()); err != nil {
			slog.Error("reminder check failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) Deliveries(ctx context.Context) ([]Delivery, error) {
	rows, err := s.DB.QueryContext(ctx, "SELECT d.id,s.name,d.due_on,d.event_kind,d.status,d.attempts,d.last_error,d.sent_at FROM deliveries d JOIN servers s ON s.id=d.server_id ORDER BY d.id DESC LIMIT 100")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Delivery{}
	for rows.Next() {
		var d Delivery
		if err = rows.Scan(&d.ID, &d.Name, &d.DueOn, &d.Kind, &d.Status, &d.Attempts, &d.LastError, &d.SentAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
