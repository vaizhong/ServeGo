package assets

import (
	"errors"
	"net"
	"net/netip"
	"regexp"
	"strings"
	"time"
)

type Address struct {
	Label string `json:"label"`
	Value string `json:"value"`
}
type Billing struct {
	Currency    string `json:"currency"`
	AmountMinor int64  `json:"amount_minor"`
	Period      string `json:"period"`
	DueOn       string `json:"due_on"`
	ExpiresOn   string `json:"expires_on"`
	AutoRenew   bool   `json:"auto_renew"`
}
type Server struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Provider  string    `json:"provider"`
	Region    string    `json:"region"`
	Purpose   string    `json:"purpose"`
	OS        string    `json:"os"`
	CPU       int       `json:"cpu"`
	MemoryMB  int       `json:"memory_mb"`
	DiskGB    int       `json:"disk_gb"`
	Tags      []string  `json:"tags"`
	Notes     string    `json:"notes"`
	Status    string    `json:"status"`
	SSHHost   string    `json:"ssh_host"`
	SSHPort   int       `json:"ssh_port"`
	SSHUser   string    `json:"ssh_user"`
	Addresses []Address `json:"addresses"`
	Billing   Billing   `json:"billing"`
	CreatedAt int64     `json:"created_at"`
	UpdatedAt int64     `json:"updated_at"`
}

var Currencies = map[string]int{"CNY": 2, "USD": 2, "EUR": 2, "GBP": 2, "JPY": 0, "HKD": 2, "SGD": 2, "AUD": 2, "CAD": 2}
var PeriodMonths = map[string]int64{"monthly": 1, "quarterly": 3, "semiannual": 6, "yearly": 12, "usage": 1, "free": 1}
var sshUserPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_.-]{0,63}$`)
var hostnamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]{0,252}$`)

func ValidDate(date string) bool {
	if date == "" {
		return true
	}
	parsed, err := time.Parse("2006-01-02", date)
	return err == nil && parsed.Year() >= 2000 && parsed.Year() <= 2200
}

func ValidAmount(amount int64, currency string, positive bool) bool {
	_, ok := Currencies[currency]
	return ok && amount >= 0 && amount <= 1_000_000_000_000 && (!positive || amount > 0)
}

func (s *Server) Validate() error {
	s.Name = strings.TrimSpace(s.Name)
	if len(s.Name) == 0 || len(s.Name) > 120 {
		return errors.New("名称必填，最多 120 字节")
	}
	for _, value := range []string{s.Provider, s.Region, s.Purpose, s.OS} {
		if len(value) > 200 {
			return errors.New("基本信息过长")
		}
	}
	if len(s.Notes) > 10000 || len(s.Tags) > 20 || len(s.Addresses) > 16 {
		return errors.New("备注、标签或地址超出数量限制")
	}
	if s.CPU < 0 || s.CPU > 1024 || s.MemoryMB < 0 || s.MemoryMB > 16_777_216 || s.DiskGB < 0 || s.DiskGB > 10_000_000 {
		return errors.New("硬件配置数值无效")
	}
	if s.Status != "active" && s.Status != "archived" {
		return errors.New("资产状态无效")
	}
	if s.SSHPort < 1 || s.SSHPort > 65535 {
		return errors.New("SSH 端口必须在 1–65535 之间")
	}
	if s.SSHUser != "" && !sshUserPattern.MatchString(s.SSHUser) {
		return errors.New("SSH 用户名格式无效")
	}
	if s.SSHHost != "" {
		if _, err := netip.ParseAddr(s.SSHHost); err != nil && (!hostnamePattern.MatchString(s.SSHHost) || net.ParseIP(s.SSHHost) != nil) {
			return errors.New("SSH 地址应为 IP 或主机名")
		}
	}
	seen := map[string]bool{}
	for i := range s.Addresses {
		a := &s.Addresses[i]
		a.Value = strings.TrimSpace(a.Value)
		ip, err := netip.ParseAddr(a.Value)
		if err != nil || len(a.Label) > 40 {
			return errors.New("网络地址必须是有效的 IPv4 或 IPv6")
		}
		a.Value = ip.String()
		if seen[a.Value] {
			return errors.New("网络地址不能重复")
		}
		seen[a.Value] = true
	}
	for _, tag := range s.Tags {
		if len(strings.TrimSpace(tag)) == 0 || len(tag) > 40 {
			return errors.New("标签不能为空且最多 40 字节")
		}
	}
	if s.Tags == nil {
		s.Tags = []string{}
	}
	if s.Addresses == nil {
		s.Addresses = []Address{}
	}
	if !ValidAmount(s.Billing.AmountMinor, s.Billing.Currency, false) {
		return errors.New("金额或币种无效")
	}
	if _, ok := PeriodMonths[s.Billing.Period]; !ok {
		return errors.New("付款周期无效")
	}
	if s.Billing.Period == "free" && s.Billing.AmountMinor != 0 {
		return errors.New("免费资产的账期金额必须为零")
	}
	if !ValidDate(s.Billing.DueOn) || !ValidDate(s.Billing.ExpiresOn) {
		return errors.New("账期日期无效")
	}
	return nil
}
