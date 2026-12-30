package assets

import (
	"context"
	"errors"
	"time"

	"servego/internal/secure"
)

type Payment struct {
	ServerName  string `json:"server_name"`
	ID          string `json:"id"`
	ServerID    string `json:"server_id"`
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
	PaidOn      string `json:"paid_on"`
	NextDueOn   string `json:"next_due_on"`
	ExpiresOn   string `json:"expires_on"`
	Note        string `json:"note"`
	CreatedAt   int64  `json:"created_at"`
}

func (st Store) Payments(ctx context.Context, id string) ([]Payment, error) {
	query := "SELECT s.name,p.id,p.server_id,p.amount_minor,p.currency,p.paid_on,p.next_due_on,p.expires_on,p.note,p.created_at FROM payments p JOIN servers s ON s.id=p.server_id"
	args := []any{}
	if id != "" {
		query += " WHERE p.server_id=?"
		args = append(args, id)
	}
	query += " ORDER BY p.paid_on DESC,p.created_at DESC,p.rowid DESC"
	rows, err := st.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Payment{}
	for rows.Next() {
		var p Payment
		if err := rows.Scan(&p.ServerName, &p.ID, &p.ServerID, &p.AmountMinor, &p.Currency, &p.PaidOn, &p.NextDueOn, &p.ExpiresOn, &p.Note, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// PaymentEntry carries the state the user reviewed, separate from the saved receipt.
type PaymentEntry struct {
	Payment
	ConfirmedMatches int      `json:"confirmed_matches"`
	ExpectedBilling  *Billing `json:"expected_billing"`
}

var ErrPaymentConflict = errors.New("账期或同日同额付款记录已变化，请重新核对后再保存")

func (st Store) RecordPayment(ctx context.Context, p PaymentEntry) error {
	tx, err := st.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Start with a write so SQLite serializes competing entries before we
	// count matches. A conflict rolls back the date change as well.
	query := "UPDATE billing SET due_on=?,expires_on=? WHERE server_id=? AND currency=?"
	args := []any{p.NextDueOn, p.ExpiresOn, p.ServerID, p.Currency}
	if prev := p.ExpectedBilling; prev != nil {
		query += " AND due_on=? AND expires_on=? AND amount_minor=? AND period=? AND auto_renew=?"
		args = append(args, prev.DueOn, prev.ExpiresOn, prev.AmountMinor, prev.Period, prev.AutoRenew)
	}
	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	if changed, err := result.RowsAffected(); err != nil {
		return err
	} else if changed == 0 {
		return ErrPaymentConflict
	}
	var matches int
	err = tx.QueryRowContext(ctx, `SELECT count(*) FROM payments
		WHERE server_id=? AND paid_on=? AND currency=? AND amount_minor=?`,
		p.ServerID, p.PaidOn, p.Currency, p.AmountMinor).Scan(&matches)
	if err != nil {
		return err
	}
	if matches != p.ConfirmedMatches {
		return ErrPaymentConflict
	}

	p.ID = secure.Token()
	now := time.Now().Unix()
	if _, err = tx.ExecContext(ctx, "INSERT INTO payments(id,server_id,amount_minor,currency,paid_on,next_due_on,expires_on,note,created_at) VALUES(?,?,?,?,?,?,?,?,?)", p.ID, p.ServerID, p.AmountMinor, p.Currency, p.PaidOn, p.NextDueOn, p.ExpiresOn, p.Note, now); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE servers SET updated_at=? WHERE id=?", now, p.ServerID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO audit_logs(action,object_id,created_at) VALUES('payment.created',?,?)", p.ServerID, now); err != nil {
		return err
	}
	return tx.Commit()
}
