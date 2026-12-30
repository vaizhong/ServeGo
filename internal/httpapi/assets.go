package httpapi

import (
	"errors"
	"net/http"
	"servego/internal/assets"
)

func (a *API) listServers(w http.ResponseWriter, r *http.Request) error {
	servers, err := a.Assets.List(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, servers)
	return nil
}
func (a *API) saveServer(w http.ResponseWriter, r *http.Request) error {
	var server assets.Server
	if err := decode(w, r, &server); err != nil {
		return err
	}
	if err := server.Validate(); err != nil {
		return problem{400, err.Error()}
	}
	create := r.Method == "POST"
	server.ID = r.PathValue("id")
	saved, err := a.Assets.Save(r.Context(), server, create)
	if err != nil {
		return err
	}
	status := 200
	if create {
		status = 201
	}
	writeJSON(w, status, saved)
	return nil
}
func (a *API) listPayments(w http.ResponseWriter, r *http.Request) error {
	payments, err := a.Assets.Payments(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, 200, payments)
	return nil
}
func (a *API) recordPayment(w http.ResponseWriter, r *http.Request) error {
	var p assets.PaymentEntry
	if err := decode(w, r, &p); err != nil {
		return err
	}
	p.ServerID = r.PathValue("id")
	if !assets.ValidAmount(p.AmountMinor, p.Currency, true) || p.PaidOn == "" || !assets.ValidDate(p.PaidOn) || !assets.ValidDate(p.NextDueOn) || !assets.ValidDate(p.ExpiresOn) || len(p.Note) > 2000 {
		return problem{400, "付款金额、日期或备注无效"}
	}
	server, err := a.Assets.Get(r.Context(), p.ServerID)
	if err != nil {
		return err
	}
	if p.ConfirmedMatches < 0 {
		return problem{400, "已核对的付款笔数无效"}
	}
	if p.ExpectedBilling != nil && p.ExpectedBilling.Currency != server.Billing.Currency {
		return problem{409, assets.ErrPaymentConflict.Error()}
	}
	if p.Currency != server.Billing.Currency {
		return problem{400, "付款币种应与当前账期币种一致"}
	}
	if err = a.Assets.RecordPayment(r.Context(), p); err != nil {
		if errors.Is(err, assets.ErrPaymentConflict) {
			return problem{409, err.Error()}
		}
		return err
	}
	writeJSON(w, 201, map[string]bool{"ok": true})
	return nil
}
