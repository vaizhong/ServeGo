package httpapi

import (
	"net/http"

	"servego/internal/assets"
)

// Only the inventory columns are transferable. In particular, no IDs, access
// credentials, SSH usernames, notes or arbitrary metadata cross this boundary.
type inventoryRow struct {
	Name     string         `json:"name"`
	Provider string         `json:"provider"`
	Region   string         `json:"region"`
	Purpose  string         `json:"purpose"`
	OS       string         `json:"os"`
	CPU      int            `json:"cpu"`
	MemoryMB int            `json:"memory_mb"`
	DiskGB   int            `json:"disk_gb"`
	Tags     []string       `json:"tags"`
	Status   string         `json:"status"`
	SSHHost  string         `json:"ssh_host"`
	SSHPort  int            `json:"ssh_port"`
	IPs      []string       `json:"ips"`
	Billing  assets.Billing `json:"billing"`
}

func (row inventoryRow) server() assets.Server {
	s := assets.Server{
		Name: row.Name, Provider: row.Provider, Region: row.Region, Purpose: row.Purpose,
		OS: row.OS, CPU: row.CPU, MemoryMB: row.MemoryMB, DiskGB: row.DiskGB, Tags: row.Tags,
		Status: row.Status, SSHHost: row.SSHHost, SSHPort: row.SSHPort, Billing: row.Billing,
	}
	for _, ip := range row.IPs {
		s.Addresses = append(s.Addresses, assets.Address{Value: ip})
	}
	return s
}

func (a *API) importServers(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		Rows   []inventoryRow `json:"rows"`
		Commit bool           `json:"commit"`
	}
	if err := decode(w, r, &input); err != nil {
		return err
	}
	if len(input.Rows) < 1 || len(input.Rows) > 100 {
		return problem{400, "每批需包含 1–100 台服务器"}
	}
	servers := make([]assets.Server, len(input.Rows))
	for i, row := range input.Rows {
		servers[i] = row.server()
	}
	issues, err := a.Assets.Import(r.Context(), servers, input.Commit)
	if err != nil {
		return err
	}
	status, imported := http.StatusOK, 0
	if input.Commit && len(issues) == 0 {
		status, imported = http.StatusCreated, len(servers)
	}
	writeJSON(w, status, map[string]any{"issues": issues, "imported": imported})
	return nil
}
