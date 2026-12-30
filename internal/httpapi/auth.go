package httpapi

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"servego/internal/assets"
	"servego/internal/database"
	"servego/internal/identity"
)

func (a *API) status(w http.ResponseWriter, r *http.Request) error {
	initialized, err := a.Identity.Initialized(r.Context())
	if err != nil {
		return err
	}
	response := map[string]any{"initialized": initialized, "authenticated": false, "timezone": a.Location.String(), "currencies": assets.Currencies, "automatic_backup": a.AutomaticBackup, "demo": a.Demo}
	if cookie, err := r.Cookie(a.cookieName()); err == nil {
		session, err := a.Identity.Session(r.Context(), cookie.Value)
		if err == nil {
			var username string
			if err = a.DB.QueryRowContext(r.Context(), "SELECT username FROM administrator WHERE id=1").Scan(&username); err != nil {
				return err
			}
			response["authenticated"] = true
			response["csrf"] = session.CSRF
			response["username"] = username
			response["version"] = a.Version
			response["verified_until"] = session.VerifiedUntil
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	writeJSON(w, 200, response)
	return nil
}
func (a *API) setup(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Username   string `json:"username"`
		Password   string `json:"password"`
		SetupToken string `json:"setup_token"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	token, err := a.Identity.Setup(r.Context(), in.SetupToken, in.Username, in.Password)
	if err != nil {
		return problem{400, err.Error()}
	}
	a.setCookie(w, token)
	writeJSON(w, 201, map[string]bool{"ok": true})
	return nil
}
func (a *API) login(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if len(in.Password) > 256 || len(in.Username) > 64 {
		return problem{400, "用户名或密码过长"}
	}
	source := a.clientIP(r)
	token, err := a.Identity.Login(r.Context(), source, in.Username, in.Password)
	if err != nil {
		if errors.Is(err, identity.ErrUnauthorized) || errors.Is(err, identity.ErrBlocked) {
			slog.Warn("login rejected", "source", source, "reason", err.Error())
		}
		return err
	}
	if err = database.Audit(r.Context(), a.DB, "session.login", ""); err != nil {
		return err
	}
	a.setCookie(w, token)
	writeJSON(w, 200, map[string]bool{"ok": true})
	return nil
}
func (a *API) logout(w http.ResponseWriter, r *http.Request) error {
	if err := a.Identity.Logout(r.Context(), r.Context().Value(sessionKey{}).(identity.Session)); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: a.cookieName(), Path: "/", MaxAge: -1, HttpOnly: true, Secure: a.SecureCookie, SameSite: http.SameSiteStrictMode})
	writeJSON(w, 200, map[string]bool{"ok": true})
	return nil
}
func (a *API) reauth(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Password string `json:"password"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if len(in.Password) > 256 {
		return problem{400, "密码过长"}
	}
	if err := a.Identity.Reauthenticate(r.Context(), r.Context().Value(sessionKey{}).(identity.Session), in.Password); err != nil {
		if errors.Is(err, identity.ErrUnauthorized) || errors.Is(err, identity.ErrBlocked) {
			slog.Warn("reauthentication rejected", "source", a.clientIP(r), "reason", err.Error())
		}
		return err
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
	return nil
}
func (a *API) changePassword(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Password string `json:"password"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if len(in.Password) < 12 || len(in.Password) > 256 {
		return problem{400, "新密码需 12–256 字节"}
	}
	if err := a.Identity.ChangePassword(r.Context(), in.Password); err != nil {
		return err
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
	return nil
}
