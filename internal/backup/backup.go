package backup

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"servego/internal/database"
	"servego/internal/secure"
)

const Header = "SERVEGO-BACKUP-V1\n"
const MaxSize = 40 << 20

type Payload struct {
	Database  []byte `json:"database"`
	KeyID     string `json:"key_id"`
	CreatedAt string `json:"created_at"`
}

func Export(ctx context.Context, db *sql.DB, keyID, password string) ([]byte, error) {
	if len(password) < 12 || len(password) > 256 {
		return nil, errors.New("备份密码需 12–256 字节")
	}
	dir, err := os.MkdirTemp("", "servego-backup-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "snapshot.db")
	if _, err = db.ExecContext(ctx, "VACUUM INTO ?", path); err != nil {
		return nil, err
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(body) > 24<<20 {
		return nil, errors.New("数据库超过首版备份大小限制（24 MiB）")
	}
	return Encode(Payload{Database: body, KeyID: keyID, CreatedAt: time.Now().UTC().Format(time.RFC3339)}, password)
}

func Encode(payload Payload, password string) ([]byte, error) {
	plain, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	salt := secure.Random(16)
	cipher, err := secure.NewVault(secure.Derive(password, salt))
	if err != nil {
		return nil, err
	}
	result := append([]byte(Header), salt...)
	return append(result, cipher.Seal(string(plain), "backup-v1")...), nil
}

func Decode(body []byte, password string) (Payload, error) {
	var payload Payload
	if len(body) > MaxSize || len(body) < len(Header)+16+28 || !bytes.HasPrefix(body, []byte(Header)) {
		return payload, errors.New("备份文件格式无效")
	}
	salt := body[len(Header) : len(Header)+16]
	cipher, err := secure.NewVault(secure.Derive(password, salt))
	if err != nil {
		return payload, err
	}
	plain, err := cipher.Open(body[len(Header)+16:], "backup-v1")
	if err != nil {
		return payload, errors.New("备份密码错误或文件已损坏")
	}
	if err = json.Unmarshal([]byte(plain), &payload); err != nil {
		return payload, err
	}
	if !bytes.HasPrefix(payload.Database, []byte("SQLite format 3\x00")) {
		return payload, errors.New("备份中的数据库格式无效")
	}
	return payload, nil
}

// Restore only creates a new database. Live databases are never overwritten.
func Restore(payload Payload, path, keyID string) error {
	if payload.KeyID != keyID {
		return errors.New("备份需要对应的原始凭据密钥")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err = file.Write(payload.Database); err != nil {
		file.Close()
		os.Remove(path)
		return err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		os.Remove(path)
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	db, err := database.Open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	var integrity string
	if err = db.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil {
		return err
	}
	if integrity != "ok" {
		return errors.New("备份数据库完整性检查失败")
	}
	if err = database.VerifyKey(db, keyID); err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM sessions")
	return err
}
