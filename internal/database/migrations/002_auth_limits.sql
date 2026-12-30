DROP TABLE login_attempts;
CREATE TABLE auth_attempts (
  scope TEXT PRIMARY KEY, failures INTEGER NOT NULL,
  blocked_until INTEGER NOT NULL, last_attempt INTEGER NOT NULL
);
