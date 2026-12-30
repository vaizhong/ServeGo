package httpapi

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"servego/internal/assets"
	"servego/internal/identity"
	"servego/internal/reminders"
	"servego/internal/vault"
)

type API struct {
	DB              *sql.DB
	Assets          assets.Store
	Identity        *identity.Service
	Vault           vault.Service
	Reminders       *reminders.Service
	Origin          string
	SecureCookie    bool
	Location        *time.Location
	AutomaticBackup bool
	Demo            bool
	Version         string
	TrustedProxies  []netip.Prefix
}
type problem struct {
	Status  int
	Message string
}

func (p problem) Error() string { return p.Message }

type endpoint func(http.ResponseWriter, *http.Request) error
type sessionKey struct{}

func (a *API) Handler(static fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if err := a.DB.PingContext(ctx); err != nil {
			http.Error(w, "unhealthy", 503)
			return
		}
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /api/status", a.wrap(a.status, false, false))
	mux.HandleFunc("POST /api/setup", a.wrap(a.setup, false, false))
	mux.HandleFunc("POST /api/login", a.wrap(a.login, false, false))
	mux.HandleFunc("POST /api/logout", a.wrap(a.logout, true, false))
	mux.HandleFunc("POST /api/reauth", a.wrap(a.reauth, true, false))
	mux.HandleFunc("POST /api/password", a.wrap(a.changePassword, true, true))
	mux.HandleFunc("GET /api/servers", a.wrap(a.listServers, true, false))
	mux.HandleFunc("GET /api/payments", a.wrap(a.listPayments, true, false))
	mux.HandleFunc("POST /api/servers", a.wrap(a.saveServer, true, false))
	mux.HandleFunc("POST /api/servers/import", a.wrap(a.importServers, true, false))
	mux.HandleFunc("PUT /api/servers/{id}", a.wrap(a.saveServer, true, false))
	mux.HandleFunc("GET /api/servers/{id}/payments", a.wrap(a.listPayments, true, false))
	mux.HandleFunc("POST /api/servers/{id}/payments", a.wrap(a.recordPayment, true, false))
	mux.HandleFunc("GET /api/servers/{id}/credentials", a.wrap(a.listCredentials, true, false))
	mux.HandleFunc("POST /api/servers/{id}/credentials", a.wrap(a.saveCredential, true, true))
	mux.HandleFunc("PUT /api/servers/{id}/credentials/{credential}", a.wrap(a.saveCredential, true, true))
	mux.HandleFunc("POST /api/credentials/{id}/reveal", a.wrap(a.revealCredential, true, true))
	mux.HandleFunc("DELETE /api/credentials/{id}", a.wrap(a.deleteCredential, true, true))
	mux.HandleFunc("GET /api/reminders", a.wrap(a.listReminders, true, false))
	mux.HandleFunc("POST /api/reminders/check", a.wrap(a.checkReminders, true, false))
	mux.HandleFunc("GET /api/settings/notifications", a.wrap(a.notificationConfig, true, false))
	mux.HandleFunc("PUT /api/settings/notifications", a.wrap(a.saveNotificationConfig, true, true))
	mux.HandleFunc("POST /api/settings/notifications/test", a.wrap(a.testNotification, true, true))
	mux.HandleFunc("POST /api/backups/export", a.wrap(a.exportBackup, true, true))
	mux.HandleFunc("GET /api/audit", a.wrap(a.audit, true, false))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 404, map[string]string{"error": "接口不存在"})
	})
	files := http.FileServerFS(static)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		files.ServeHTTP(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if a.SecureCookie {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		mux.ServeHTTP(w, r)
	})
}

func (a *API) wrap(fn endpoint, auth, recent bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var err error
		if r.Method != "GET" && r.Method != "HEAD" {
			if r.Header.Get("Origin") != a.Origin {
				a.respondError(w, problem{403, "请求来源不受信任"})
				return
			}
		}
		if auth {
			cookie, cookieErr := r.Cookie(a.cookieName())
			if cookieErr != nil {
				a.respondError(w, problem{401, "请先登录"})
				return
			}
			session, sessionErr := a.Identity.Session(r.Context(), cookie.Value)
			if sessionErr != nil {
				if errors.Is(sessionErr, sql.ErrNoRows) {
					sessionErr = problem{401, "登录已过期，请重新登录"}
				}
				a.respondError(w, sessionErr)
				return
			}
			if r.Method != "GET" && r.Method != "HEAD" && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(session.CSRF)) != 1 {
				a.respondError(w, problem{403, "安全验证失败，请刷新页面"})
				return
			}
			// The in-memory demo never handles sensitive operations, even after reauthentication.
			if recent && a.Demo {
				a.respondError(w, problem{403, "试用环境已停用凭据、通知配置、加密备份和密码修改"})
				return
			}
			if recent && session.VerifiedUntil <= time.Now().Unix() {
				a.respondError(w, problem{428, "请重新验证登录密码"})
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), sessionKey{}, session))
		}
		err = fn(w, r)
		if err != nil {
			a.respondError(w, err)
		}
	}
}

func (a *API) respondError(w http.ResponseWriter, err error) {
	status, message := 500, "操作失败，请查看服务日志"
	var p problem
	if errors.As(err, &p) {
		status, message = p.Status, p.Message
	} else if errors.Is(err, sql.ErrNoRows) {
		status, message = 404, "记录不存在"
	} else if errors.Is(err, identity.ErrUnauthorized) {
		status, message = 401, err.Error()
	} else if errors.Is(err, identity.ErrBlocked) {
		status, message = 429, err.Error()
		w.Header().Set("Retry-After", "300")
	} else {
		slog.Error("request failed", "error", err)
	}
	writeJSON(w, status, map[string]string{"error": message})
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func decode(w http.ResponseWriter, r *http.Request, value any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return problem{415, "请求需要 application/json"}
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return problem{400, "请求内容格式无效"}
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return problem{400, "请求只能包含一个 JSON 对象"}
	}
	return nil
}
func (a *API) cookieName() string {
	if a.Demo {
		return "servego-demo"
	}
	if a.SecureCookie {
		return "__Host-servego"
	}
	return "servego-dev"
}
func (a *API) setCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{Name: a.cookieName(), Value: token, Path: "/", HttpOnly: true, Secure: a.SecureCookie, SameSite: http.SameSiteStrictMode, MaxAge: 12 * 3600})
}
