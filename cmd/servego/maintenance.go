package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"servego/internal/database"
	"servego/internal/identity"
	"servego/internal/secure"
	"servego/internal/vault"
)

func printSetupToken(service *identity.Service) error {
	token, err := service.IssueSetupToken(context.Background())
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, token)
	return nil
}

// Rotation produces a separate data/key pair; the original pair stays recoverable.
func rotateKey(ctx context.Context, source *sql.DB, old *secure.Vault, output string, owner int) error {
	if err := os.Mkdir(output, 0700); err != nil {
		return err
	}
	dataDir, keyDir := filepath.Join(output, "data"), filepath.Join(output, "secrets")
	for _, dir := range []string{dataDir, keyDir} {
		if err := os.Mkdir(dir, 0700); err != nil {
			return err
		}
	}
	key := secure.Random(32)
	keyPath := filepath.Join(keyDir, "master.key")
	if err := writeExclusive(keyPath, key); err != nil {
		return err
	}
	next, err := secure.NewVault(key)
	if err != nil {
		return err
	}
	dbPath := filepath.Join(dataDir, "servego.db")
	if _, err = source.ExecContext(ctx, "VACUUM INTO ?", dbPath); err != nil {
		return err
	}
	target, err := database.Open(dbPath)
	if err != nil {
		return err
	}
	defer target.Close()
	if err = (vault.Service{DB: target, Cipher: old}).Rotate(ctx, next); err != nil {
		return err
	}
	if err = target.Close(); err != nil {
		return err
	}
	if runtime.GOOS != "windows" && owner >= 0 {
		for _, path := range []string{output, dataDir, keyDir, keyPath, dbPath} {
			if err = os.Chown(path, owner, owner); err != nil {
				return err
			}
		}
	}
	fmt.Fprintf(os.Stdout, "密钥轮换完成：%s\n请验证新目录，再切换数据与密钥路径；历史备份仍需原密钥。\n", output)
	return nil
}
