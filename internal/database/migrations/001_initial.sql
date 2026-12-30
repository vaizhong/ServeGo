CREATE TABLE app_meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE administrator (
  id INTEGER PRIMARY KEY CHECK (id = 1), username TEXT NOT NULL,
  password_hash TEXT NOT NULL, created_at INTEGER NOT NULL
);
CREATE TABLE sessions (
  token_hash TEXT PRIMARY KEY, csrf TEXT NOT NULL, expires_at INTEGER NOT NULL,
  last_seen INTEGER NOT NULL, verified_until INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE login_attempts (id INTEGER PRIMARY KEY CHECK (id = 1), failures INTEGER NOT NULL DEFAULT 0, blocked_until INTEGER NOT NULL DEFAULT 0);
INSERT INTO login_attempts(id) VALUES(1);
CREATE TABLE servers (
  id TEXT PRIMARY KEY, name TEXT NOT NULL, provider TEXT NOT NULL DEFAULT '',
  region TEXT NOT NULL DEFAULT '', purpose TEXT NOT NULL DEFAULT '', os TEXT NOT NULL DEFAULT '',
  cpu INTEGER NOT NULL DEFAULT 0 CHECK(cpu >= 0), memory_mb INTEGER NOT NULL DEFAULT 0 CHECK(memory_mb >= 0),
  disk_gb INTEGER NOT NULL DEFAULT 0 CHECK(disk_gb >= 0), tags TEXT NOT NULL DEFAULT '[]',
  notes TEXT NOT NULL DEFAULT '', status TEXT NOT NULL CHECK(status IN ('active','archived')),
  ssh_host TEXT NOT NULL DEFAULT '', ssh_port INTEGER NOT NULL DEFAULT 22 CHECK(ssh_port BETWEEN 1 AND 65535),
  ssh_user TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL
);
CREATE TABLE addresses (
  id INTEGER PRIMARY KEY, server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
  label TEXT NOT NULL, value TEXT NOT NULL, UNIQUE(server_id,value)
);
CREATE TABLE billing (
  server_id TEXT PRIMARY KEY REFERENCES servers(id) ON DELETE CASCADE,
  currency TEXT NOT NULL, amount_minor INTEGER NOT NULL CHECK(amount_minor >= 0),
  period TEXT NOT NULL, due_on TEXT NOT NULL DEFAULT '', expires_on TEXT NOT NULL DEFAULT '',
  auto_renew INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE payments (
  id TEXT PRIMARY KEY, server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
  amount_minor INTEGER NOT NULL CHECK(amount_minor > 0), currency TEXT NOT NULL,
  paid_on TEXT NOT NULL, next_due_on TEXT NOT NULL, expires_on TEXT NOT NULL,
  note TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL
);
CREATE INDEX payments_server_date ON payments(server_id,paid_on DESC);
CREATE TABLE credentials (
  id TEXT PRIMARY KEY, server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
  title TEXT NOT NULL, kind TEXT NOT NULL CHECK(kind IN ('password','private_key')),
  ciphertext BLOB NOT NULL, key_id TEXT NOT NULL, updated_at INTEGER NOT NULL
);
CREATE TABLE settings (key TEXT PRIMARY KEY, ciphertext BLOB NOT NULL);
CREATE TABLE deliveries (
  id INTEGER PRIMARY KEY, server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
  event_kind TEXT NOT NULL, due_on TEXT NOT NULL, threshold INTEGER NOT NULL,
  channel TEXT NOT NULL, status TEXT NOT NULL CHECK(status IN ('pending','sent','failed')),
  attempts INTEGER NOT NULL DEFAULT 0, last_error TEXT NOT NULL DEFAULT '',
  attempted_at INTEGER NOT NULL DEFAULT 0, sent_at INTEGER NOT NULL DEFAULT 0,
  UNIQUE(server_id,event_kind,due_on,threshold,channel)
);
CREATE TABLE audit_logs (
  id INTEGER PRIMARY KEY, action TEXT NOT NULL, object_id TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL
);
