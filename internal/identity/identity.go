package identity

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"time"

	"servego/internal/secure"
)

var ErrUnauthorized = errors.New("用户名或密码错误")
var ErrBlocked = errors.New("尝试次数过多，请在 5 分钟后重试")

type Service struct {
	DB *sql.DB
	mu sync.Mutex
}
type Session struct {
	TokenHash     string
	CSRF          string
	ExpiresAt     int64
	LastSeen      int64
	VerifiedUntil int64
}

func (s *Service) Initialized(ctx context.Context) (bool, error) {
	var count int
	err := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM administrator").Scan(&count)
	return count == 1, err
}

func (s *Service) Setup(ctx context.Context, setupToken, username, password string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	username = strings.TrimSpace(username)
	if len(username) < 2 || len(username) > 64 || len(password) < 12 || len(password) > 256 {
		return "", errors.New("用户名需 2–64 字节，密码需 12–256 字节")
	}
	initialized, err := s.Initialized(ctx)
	if err != nil {
		return "", err
	}
	if initialized {
		return "", errors.New("管理员已创建")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var digest string
	if err = tx.QueryRowContext(ctx, "SELECT value FROM app_meta WHERE key='setup_token'").Scan(&digest); errors.Is(err, sql.ErrNoRows) {
		return "", ErrSetupToken
	} else if err != nil {
		return "", err
	}
	if len(setupToken) != 43 || !sameToken(digest, setupToken) {
		return "", ErrSetupToken
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO administrator(id,username,password_hash,created_at) VALUES(1,?,?,?)", username, secure.HashPassword(password), time.Now().Unix())
	if err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM app_meta WHERE key='setup_token'"); err != nil {
		return "", err
	}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	return s.newSession(ctx)
}

func (s *Service) Login(ctx context.Context, source, username, password string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.verifyLocked(ctx, "login:"+secure.Digest(source), username, password); err != nil {
		return "", err
	}
	return s.newSession(ctx)
}

func (s *Service) verifyLocked(ctx context.Context, scope, username, password string) error {
	if err := s.checkAttempt(ctx, scope); err != nil {
		return err
	}
	var actual, hash string
	if err := s.DB.QueryRowContext(ctx, "SELECT username,password_hash FROM administrator WHERE id=1").Scan(&actual, &hash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUnauthorized
		}
		return err
	}
	valid := secure.CheckPassword(hash, password)
	if !valid || (strings.HasPrefix(scope, "login:") && username != actual) {
		if err := s.failedAttempt(ctx, scope); err != nil {
			return err
		}
		return ErrUnauthorized
	}
	_, err := s.DB.ExecContext(ctx, "DELETE FROM auth_attempts WHERE scope=?", scope)
	return err
}

func (s *Service) newSession(ctx context.Context) (string, error) {
	token := secure.Token()
	now := time.Now().Unix()
	_, err := s.DB.ExecContext(ctx, "INSERT INTO sessions(token_hash,csrf,expires_at,last_seen) VALUES(?,?,?,?)", secure.Digest(token), secure.Token(), now+12*3600, now)
	return token, err
}

func (s *Service) Session(ctx context.Context, token string) (Session, error) {
	var session Session
	err := s.DB.QueryRowContext(ctx, "SELECT token_hash,csrf,expires_at,last_seen,verified_until FROM sessions WHERE token_hash=?", secure.Digest(token)).Scan(&session.TokenHash, &session.CSRF, &session.ExpiresAt, &session.LastSeen, &session.VerifiedUntil)
	if err != nil {
		return session, err
	}
	now := time.Now().Unix()
	if session.ExpiresAt <= now || session.LastSeen < now-1800 {
		_, err = s.DB.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash=?", session.TokenHash)
		if err != nil {
			return session, err
		}
		return session, sql.ErrNoRows
	}
	_, err = s.DB.ExecContext(ctx, "UPDATE sessions SET last_seen=? WHERE token_hash=?", now, session.TokenHash)
	return session, err
}

func (s *Service) Reauthenticate(ctx context.Context, session Session, password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.verifyLocked(ctx, "reauth:"+session.TokenHash, "", password); err != nil {
		return err
	}
	_, err := s.DB.ExecContext(ctx, "UPDATE sessions SET verified_until=? WHERE token_hash=?", time.Now().Unix()+300, session.TokenHash)
	return err
}

func (s *Service) Logout(ctx context.Context, session Session) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash=?", session.TokenHash)
	return err
}

func (s *Service) ChangePassword(ctx context.Context, password string) error {
	if len(password) < 12 || len(password) > 256 {
		return errors.New("新密码需 12–256 字节")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "UPDATE administrator SET password_hash=? WHERE id=1", secure.HashPassword(password)); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM sessions"); err != nil {
		return err
	}
	return tx.Commit()
}
