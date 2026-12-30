package assets

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"servego/internal/secure"
)

type Store struct{ DB *sql.DB }

const selectServer = `SELECT s.id,s.name,s.provider,s.region,s.purpose,s.os,s.cpu,s.memory_mb,s.disk_gb,s.tags,s.notes,s.status,s.ssh_host,s.ssh_port,s.ssh_user,s.created_at,s.updated_at,b.currency,b.amount_minor,b.period,b.due_on,b.expires_on,b.auto_renew FROM servers s JOIN billing b ON b.server_id=s.id`

type scanner interface{ Scan(...any) error }

func scanServer(row scanner) (Server, error) {
	var s Server
	var tags string
	err := row.Scan(&s.ID, &s.Name, &s.Provider, &s.Region, &s.Purpose, &s.OS, &s.CPU, &s.MemoryMB, &s.DiskGB, &tags, &s.Notes, &s.Status, &s.SSHHost, &s.SSHPort, &s.SSHUser, &s.CreatedAt, &s.UpdatedAt, &s.Billing.Currency, &s.Billing.AmountMinor, &s.Billing.Period, &s.Billing.DueOn, &s.Billing.ExpiresOn, &s.Billing.AutoRenew)
	if err != nil {
		return s, err
	}
	err = json.Unmarshal([]byte(tags), &s.Tags)
	s.Addresses = []Address{}
	return s, err
}

func (st Store) List(ctx context.Context) ([]Server, error) {
	rows, err := st.DB.QueryContext(ctx, selectServer+" ORDER BY s.created_at DESC,s.name")
	if err != nil {
		return nil, err
	}
	servers := []Server{}
	index := map[string]int{}
	for rows.Next() {
		s, err := scanServer(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		index[s.ID] = len(servers)
		servers = append(servers, s)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	addresses, err := st.DB.QueryContext(ctx, "SELECT server_id,label,value FROM addresses ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer addresses.Close()
	for addresses.Next() {
		var id string
		var a Address
		if err := addresses.Scan(&id, &a.Label, &a.Value); err != nil {
			return nil, err
		}
		if i, ok := index[id]; ok {
			servers[i].Addresses = append(servers[i].Addresses, a)
		}
	}
	return servers, addresses.Err()
}

func (st Store) Get(ctx context.Context, id string) (Server, error) {
	s, err := scanServer(st.DB.QueryRowContext(ctx, selectServer+" WHERE s.id=?", id))
	if err != nil {
		return s, err
	}
	rows, err := st.DB.QueryContext(ctx, "SELECT label,value FROM addresses WHERE server_id=? ORDER BY id", id)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var a Address
		if err := rows.Scan(&a.Label, &a.Value); err != nil {
			return s, err
		}
		s.Addresses = append(s.Addresses, a)
	}
	return s, rows.Err()
}

func (st Store) Save(ctx context.Context, s Server, create bool) (Server, error) {
	if err := s.Validate(); err != nil {
		return s, err
	}
	tx, err := st.DB.BeginTx(ctx, nil)
	if err != nil {
		return s, err
	}
	defer tx.Rollback()
	if err := saveServer(ctx, tx, &s, create); err != nil {
		return s, err
	}
	if err := tx.Commit(); err != nil {
		return s, err
	}
	return st.Get(ctx, s.ID)
}

// saveServer writes one validated asset and its audit entry in the caller's transaction.
func saveServer(ctx context.Context, tx *sql.Tx, s *Server, create bool) error {
	var err error
	now := time.Now().Unix()
	tags, _ := json.Marshal(s.Tags)
	if create {
		s.ID = secure.Token()
		s.CreatedAt = now
		_, err = tx.ExecContext(ctx, `INSERT INTO servers(id,name,provider,region,purpose,os,cpu,memory_mb,disk_gb,tags,notes,status,ssh_host,ssh_port,ssh_user,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, s.ID, s.Name, s.Provider, s.Region, s.Purpose, s.OS, s.CPU, s.MemoryMB, s.DiskGB, string(tags), s.Notes, s.Status, s.SSHHost, s.SSHPort, s.SSHUser, now, now)
	} else {
		var result sql.Result
		result, err = tx.ExecContext(ctx, `UPDATE servers SET name=?,provider=?,region=?,purpose=?,os=?,cpu=?,memory_mb=?,disk_gb=?,tags=?,notes=?,status=?,ssh_host=?,ssh_port=?,ssh_user=?,updated_at=? WHERE id=?`, s.Name, s.Provider, s.Region, s.Purpose, s.OS, s.CPU, s.MemoryMB, s.DiskGB, string(tags), s.Notes, s.Status, s.SSHHost, s.SSHPort, s.SSHUser, now, s.ID)
		if err == nil {
			var count int64
			count, err = result.RowsAffected()
			if err == nil && count == 0 {
				return sql.ErrNoRows
			}
		}
	}
	if err != nil {
		return err
	}
	b := s.Billing
	_, err = tx.ExecContext(ctx, `INSERT INTO billing(server_id,currency,amount_minor,period,due_on,expires_on,auto_renew) VALUES(?,?,?,?,?,?,?) ON CONFLICT(server_id) DO UPDATE SET currency=excluded.currency,amount_minor=excluded.amount_minor,period=excluded.period,due_on=excluded.due_on,expires_on=excluded.expires_on,auto_renew=excluded.auto_renew`, s.ID, b.Currency, b.AmountMinor, b.Period, b.DueOn, b.ExpiresOn, b.AutoRenew)
	if err != nil {
		return err
	}
	if !create {
		if _, err = tx.ExecContext(ctx, "DELETE FROM addresses WHERE server_id=?", s.ID); err != nil {
			return err
		}
	}
	for _, a := range s.Addresses {
		if _, err = tx.ExecContext(ctx, "INSERT INTO addresses(server_id,label,value) VALUES(?,?,?)", s.ID, a.Label, a.Value); err != nil {
			return err
		}
	}
	action := "asset.updated"
	if create {
		action = "asset.created"
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO audit_logs(action,object_id,created_at) VALUES(?,?,?)", action, s.ID, now)
	return err
}
