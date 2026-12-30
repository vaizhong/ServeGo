package identity

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"servego/internal/secure"
)

var ErrSetupToken = errors.New("初始化码无效或已使用")

// IssueSetupToken is a local CLI operation. Only its digest is persisted.
func (s *Service) IssueSetupToken(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ready, err := s.Initialized(ctx)
	if err != nil {
		return "", err
	}
	if ready {
		return "", errors.New("管理员已创建，不能生成初始化码")
	}
	token := secure.Token()
	_, err = s.DB.ExecContext(ctx, "INSERT INTO app_meta(key,value) VALUES('setup_token',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", secure.Digest(token))
	return token, err
}

func (s *Service) checkAttempt(ctx context.Context, scope string) error {
	now := time.Now().Unix()
	if _, err := s.DB.ExecContext(ctx, "DELETE FROM auth_attempts WHERE last_attempt<?", now-300); err != nil {
		return err
	}
	var count int
	err := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM auth_attempts WHERE scope=? AND blocked_until>?", scope, now).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrBlocked
	}
	return nil
}

func (s *Service) failedAttempt(ctx context.Context, scope string) error {
	now := time.Now().Unix()
	_, err := s.DB.ExecContext(ctx, `INSERT INTO auth_attempts(scope,failures,blocked_until,last_attempt) VALUES(?,1,0,?)
	ON CONFLICT(scope) DO UPDATE SET failures=failures+1, blocked_until=CASE WHEN failures+1>=5 THEN ? ELSE 0 END,last_attempt=excluded.last_attempt`, scope, now, now+300)
	return err
}

func sameToken(digest, token string) bool {
	return subtle.ConstantTimeCompare([]byte(digest), []byte(secure.Digest(token))) == 1
}
