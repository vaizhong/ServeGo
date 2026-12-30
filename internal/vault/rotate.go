package vault

import (
	"context"
	"fmt"
	"servego/internal/secure"
)

func (s Service) Rotate(ctx context.Context, next *secure.Vault) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var keyID string
	if err = tx.QueryRowContext(ctx, "SELECT value FROM app_meta WHERE key='key_id'").Scan(&keyID); err != nil {
		return err
	}
	if keyID != s.Cipher.ID {
		return fmt.Errorf("轮换需要对应的原始密钥")
	}
	type item struct {
		id, kind   string
		ciphertext []byte
	}
	rows, err := tx.QueryContext(ctx, "SELECT id,kind,ciphertext FROM credentials")
	if err != nil {
		return err
	}
	var credentials []item
	for rows.Next() {
		var c item
		if err = rows.Scan(&c.id, &c.kind, &c.ciphertext); err != nil {
			rows.Close()
			return err
		}
		credentials = append(credentials, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, c := range credentials {
		plain, err := s.Cipher.Open(c.ciphertext, c.id+":"+c.kind)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE credentials SET ciphertext=?,key_id=? WHERE id=?", next.Seal(plain, c.id+":"+c.kind), next.ID, c.id); err != nil {
			return err
		}
	}
	rows, err = tx.QueryContext(ctx, "SELECT key,ciphertext FROM settings")
	if err != nil {
		return err
	}
	var settings []item
	for rows.Next() {
		var c item
		if err = rows.Scan(&c.id, &c.ciphertext); err != nil {
			rows.Close()
			return err
		}
		settings = append(settings, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, c := range settings {
		plain, err := s.Cipher.Open(c.ciphertext, "setting:"+c.id)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE settings SET ciphertext=? WHERE key=?", next.Seal(plain, "setting:"+c.id), c.id); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, "UPDATE app_meta SET value=? WHERE key='key_id'", next.ID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM sessions"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO audit_logs(action,created_at) VALUES('key.rotated',unixepoch())"); err != nil {
		return err
	}
	return tx.Commit()
}
