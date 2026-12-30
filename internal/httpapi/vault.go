package httpapi

import (
	"database/sql"
	"errors"
	"net/http"
	"servego/internal/vault"
)

func (a *API) listCredentials(w http.ResponseWriter, r *http.Request) error {
	credentials, err := a.Vault.List(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, 200, credentials)
	return nil
}
func (a *API) saveCredential(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Title  string `json:"title"`
		Kind   string `json:"kind"`
		Secret string `json:"secret"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if _, err := a.Assets.Get(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	create := r.Method == "POST"
	c, err := a.Vault.Save(r.Context(), vault.Credential{ID: r.PathValue("credential"), ServerID: r.PathValue("id"), Title: in.Title, Kind: in.Kind}, in.Secret, create)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return err
		}
		return problem{400, err.Error()}
	}
	writeJSON(w, 200, c)
	return nil
}
func (a *API) revealCredential(w http.ResponseWriter, r *http.Request) error {
	value, err := a.Vault.Reveal(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]string{"secret": value})
	return nil
}
func (a *API) deleteCredential(w http.ResponseWriter, r *http.Request) error {
	if err := a.Vault.Delete(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
	return nil
}
