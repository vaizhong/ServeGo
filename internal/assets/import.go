package assets

import (
	"context"
	"database/sql"
	"strings"
)

type ImportIssue struct {
	Index   int    `json:"index"`
	Message string `json:"message"`
}

// Import checks the whole batch against one snapshot, including archived assets.
// A preview has no side effects. A commit always rechecks before writing.
func (st Store) Import(ctx context.Context, servers []Server, commit bool) ([]ImportIssue, error) {
	tx, err := st.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	existing, err := importKeys(ctx, tx)
	if err != nil {
		return nil, err
	}
	seen := make(map[[2]string]bool)
	issues := []ImportIssue{}
	for i := range servers {
		server := &servers[i]
		key := importKey(server.Name, server.Provider)
		err := server.Validate()
		switch {
		case err != nil:
			issues = append(issues, ImportIssue{i, err.Error()})
		case existing[key]:
			issues = append(issues, ImportIssue{i, "该服务商下已有同名服务器，请检查在用和归档资产"})
		case seen[key]:
			issues = append(issues, ImportIssue{i, "表格中存在同名、同服务商的重复记录"})
		default:
			seen[key] = true
		}
	}
	if !commit || len(issues) > 0 {
		return issues, nil
	}
	for i := range servers {
		if err := saveServer(ctx, tx, &servers[i], true); err != nil {
			return nil, err
		}
	}
	return issues, tx.Commit()
}

func importKey(name, provider string) [2]string {
	return [2]string{strings.ToLower(strings.TrimSpace(name)), strings.ToLower(strings.TrimSpace(provider))}
}

func importKeys(ctx context.Context, tx *sql.Tx) (map[[2]string]bool, error) {
	rows, err := tx.QueryContext(ctx, "SELECT name,provider FROM servers")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := make(map[[2]string]bool)
	for rows.Next() {
		var name, provider string
		if err := rows.Scan(&name, &provider); err != nil {
			return nil, err
		}
		keys[importKey(name, provider)] = true
	}
	return keys, rows.Err()
}
