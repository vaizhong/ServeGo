package httpapi

import (
	"fmt"
	"net/http"
	"net/url"
	"servego/internal/backup"
	"servego/internal/database"
	"servego/internal/reminders"
	"time"
)

func (a *API) listReminders(w http.ResponseWriter, r *http.Request) error {
	servers, err := a.Assets.List(r.Context())
	if err != nil {
		return err
	}
	deliveries, err := a.Reminders.Deliveries(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"events": reminders.Events(servers, time.Now(), a.Location), "deliveries": deliveries})
	return nil
}
func (a *API) checkReminders(w http.ResponseWriter, r *http.Request) error {
	if err := a.Reminders.RunOnce(r.Context(), time.Now()); err != nil {
		return err
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
	return nil
}
func (a *API) notificationConfig(w http.ResponseWriter, r *http.Request) error {
	cfg, err := a.Reminders.Config(r.Context())
	if err != nil {
		return err
	}
	host := ""
	if cfg.WebhookURL != "" {
		u, err := url.Parse(cfg.WebhookURL)
		if err != nil {
			return err
		}
		host = u.Host
	}
	writeJSON(w, 200, map[string]any{"enabled": cfg.Enabled, "configured": cfg.WebhookURL != "", "host": host})
	return nil
}
func (a *API) saveNotificationConfig(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Enabled    bool   `json:"enabled"`
		WebhookURL string `json:"webhook_url"`
		Clear      bool   `json:"clear"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	cfg, err := a.Reminders.Config(r.Context())
	if err != nil {
		return err
	}
	cfg.Enabled = in.Enabled
	if in.Clear {
		cfg.WebhookURL = ""
	} else if in.WebhookURL != "" {
		cfg.WebhookURL = in.WebhookURL
	}
	if err = a.Reminders.SaveConfig(r.Context(), cfg); err != nil {
		return problem{400, err.Error()}
	}
	if err = database.Audit(r.Context(), a.DB, "notification.updated", ""); err != nil {
		return err
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
	return nil
}
func (a *API) testNotification(w http.ResponseWriter, r *http.Request) error {
	cfg, err := a.Reminders.Config(r.Context())
	if err != nil {
		return err
	}
	if cfg.WebhookURL == "" {
		return problem{400, "请先配置通知地址"}
	}
	if err = a.Reminders.Send(r.Context(), cfg, reminders.Event{Name: "ServeGo 测试通知", Kind: "test", DueOn: time.Now().In(a.Location).Format("2006-01-02"), Days: 7}); err != nil {
		return problem{502, err.Error()}
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
	return nil
}
func (a *API) exportBackup(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Password string `json:"password"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if len(in.Password) < 12 || len(in.Password) > 256 {
		return problem{400, "备份密码需 12–256 字节"}
	}
	body, err := backup.Export(r.Context(), a.DB, a.Vault.Cipher.ID, in.Password)
	if err != nil {
		return err
	}
	if err = database.Audit(r.Context(), a.DB, "backup.exported", ""); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="servego-%s.sgb"`, time.Now().In(a.Location).Format("20060102-150405")))
	w.WriteHeader(200)
	_, err = w.Write(body)
	return err
}
func (a *API) audit(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.DB.QueryContext(r.Context(), "SELECT id,action,object_id,created_at FROM audit_logs ORDER BY id DESC LIMIT 100")
	if err != nil {
		return err
	}
	defer rows.Close()
	type log struct {
		ID        int64  `json:"id"`
		Action    string `json:"action"`
		ObjectID  string `json:"object_id"`
		CreatedAt int64  `json:"created_at"`
	}
	out := []log{}
	for rows.Next() {
		var v log
		if err = rows.Scan(&v.ID, &v.Action, &v.ObjectID, &v.CreatedAt); err != nil {
			return err
		}
		out = append(out, v)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	writeJSON(w, 200, out)
	return nil
}
