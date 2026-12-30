package vault

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"servego/internal/secure"
)

type Service struct {
	DB     *sql.DB
	Cipher *secure.Vault
}
type Credential struct {
	ID        string `json:"id"`
	ServerID  string `json:"server_id"`
	Title     string `json:"title"`
	Kind      string `json:"kind"`
	UpdatedAt int64  `json:"updated_at"`
}

func (s Service) List(ctx context.Context, serverID string) ([]Credential, error) {
	rows, err := s.DB.QueryContext(ctx, "SELECT id,server_id,title,kind,updated_at FROM credentials WHERE server_id=? ORDER BY updated_at DESC", serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Credential{}
	for rows.Next() {
		var c Credential
		if err := rows.Scan(&c.ID, &c.ServerID, &c.Title, &c.Kind, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s Service) Save(ctx context.Context, c Credential, secret string, create bool) (Credential, error) {
	if c.Title == "" || len(c.Title) > 120 || (c.Kind != "password" && c.Kind != "private_key") {
		return c, errors.New("凭据名称或类型无效")
	}
	if len(secret) > 65536 || (create && secret == "") {
		return c, errors.New("凭据内容必填，最多 64 KiB")
	}
	if create {
		c.ID = secure.Token()
	}
	c.UpdatedAt = time.Now().Unix()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return c, err
	}
	defer tx.Rollback()
	if create {
		_, err = tx.ExecContext(ctx, "INSERT INTO credentials(id,server_id,title,kind,ciphertext,key_id,updated_at) VALUES(?,?,?,?,?,?,?)", c.ID, c.ServerID, c.Title, c.Kind, s.Cipher.Seal(secret, c.ID+":"+c.Kind), s.Cipher.ID, c.UpdatedAt)
	} else {
		var storedKind string
		if err = tx.QueryRowContext(ctx, "SELECT kind FROM credentials WHERE id=? AND server_id=?", c.ID, c.ServerID).Scan(&storedKind); err != nil {
			return c, err
		}
		if storedKind != c.Kind {
			return c, errors.New("修改凭据时不能改变类型")
		}
		if secret == "" {
			_, err = tx.ExecContext(ctx, "UPDATE credentials SET title=?,updated_at=? WHERE id=?", c.Title, c.UpdatedAt, c.ID)
		} else {
			_, err = tx.ExecContext(ctx, "UPDATE credentials SET title=?,ciphertext=?,key_id=?,updated_at=? WHERE id=?", c.Title, s.Cipher.Seal(secret, c.ID+":"+c.Kind), s.Cipher.ID, c.UpdatedAt, c.ID)
		}
	}
	if err != nil {
		return c, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO audit_logs(action,object_id,created_at) VALUES('credential.saved',?,?)", c.ID, c.UpdatedAt); err != nil {
		return c, err
	}
	return c, tx.Commit()
}

func (s Service) Reveal(ctx context.Context, id string) (string, error) {
	var ciphertext []byte
	var kind, keyID string
	if err := s.DB.QueryRowContext(ctx, "SELECT ciphertext,kind,key_id FROM credentials WHERE id=?", id).Scan(&ciphertext, &kind, &keyID); err != nil {
		return "", err
	}
	if keyID != s.Cipher.ID {
		return "", errors.New("凭据密钥不匹配")
	}
	value, err := s.Cipher.Open(ciphertext, id+":"+kind)
	if err != nil {
		return "", err
	}
	_, err = s.DB.ExecContext(ctx, "INSERT INTO audit_logs(action,object_id,created_at) VALUES('credential.revealed',?,?)", id, time.Now().Unix())
	if err != nil {
		return "", err
	}
	return value, nil
}

func (s Service) Delete(ctx context.Context, id string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "DELETE FROM credentials WHERE id=?", id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO audit_logs(action,object_id,created_at) VALUES('credential.deleted',?,?)", id, time.Now().Unix()); err != nil {
		return err
	}
	return tx.Commit()
}

func (s Service) Setting(ctx context.Context, key string) (string, error) {
	var ciphertext []byte
	if err := s.DB.QueryRowContext(ctx, "SELECT ciphertext FROM settings WHERE key=?", key).Scan(&ciphertext); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return s.Cipher.Open(ciphertext, "setting:"+key)
}

func (s Service) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO settings(key,ciphertext) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET ciphertext=excluded.ciphertext", key, s.Cipher.Seal(value, "setting:"+key))
	return err
}
