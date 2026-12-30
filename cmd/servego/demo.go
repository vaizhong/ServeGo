package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"servego/internal/assets"
	"servego/internal/database"
	"servego/internal/secure"
)

// A separate command and flag set keep production paths, environment variables
// and scheduled jobs completely outside the demo's lifetime.
func runDemo(args []string) error {
	flags := flag.NewFlagSet("demo", flag.ContinueOnError)
	port := flags.Int("port", 18881, "本机试用端口")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *port < 1 || *port > 65535 {
		return errors.New("用法：servego demo [--port 18881]，端口范围为 1–65535")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	db, err := database.OpenMemory()
	if err != nil {
		return err
	}
	defer db.Close()
	cipher, err := secure.NewVault(secure.Random(32))
	if err != nil {
		return err
	}
	location, err := time.LoadLocation("Asia/Singapore")
	if err != nil {
		return err
	}
	listen := fmt.Sprintf("127.0.0.1:%d", *port)
	api := newAPI(db, cipher, location, "http://"+listen)
	api.Demo = true
	code, err := api.Identity.IssueSetupToken(ctx)
	if err != nil {
		return err
	}
	password := secure.Token()[:18]
	if _, err = api.Identity.Setup(ctx, code, "demo", password); err != nil {
		return err
	}
	if err = seedDemo(ctx, api.Assets, time.Now().In(location)); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", listen)
	if err != nil {
		return err
	}
	fmt.Printf("ServeGo 本机试用  %s\n用户名  demo\n临时密码  %s\n仅使用虚构数据。按 Ctrl+C 结束，所有更改随进程清空。\n", api.Origin, password)
	return serveHTTP(ctx, listener, api)
}

func seedDemo(ctx context.Context, store assets.Store, now time.Time) error {
	date := func(days int) string { return now.AddDate(0, 0, days).Format(time.DateOnly) }
	// Addresses are reserved for documentation. The dates move with the demo.
	nodes := []struct {
		name, provider, region, purpose string
		cores, ramGB, diskGB            int
		billing                         assets.Billing
		lastPaid                        int
	}{
		{"edge-tokyo", "Northstar", "东京", "边缘缓存", 2, 2, 40, assets.Billing{Period: "monthly", Currency: "USD", AmountMinor: 650, DueOn: date(-2), ExpiresOn: date(2)}, -33},
		{"app-sg-01", "Pine Cloud", "新加坡", "应用服务", 4, 8, 120, assets.Billing{Period: "monthly", Currency: "USD", AmountMinor: 2400, DueOn: date(3), ExpiresOn: date(3), AutoRenew: true}, -27},
		{"build-hk", "云栈", "香港", "构建节点", 4, 4, 80, assets.Billing{Period: "quarterly", Currency: "CNY", AmountMinor: 19800, DueOn: date(6), ExpiresOn: date(9)}, -86},
		{"vault-fra", "Northstar", "法兰克福", "异地备份", 2, 4, 500, assets.Billing{Period: "yearly", Currency: "USD", AmountMinor: 9600, DueOn: date(18), ExpiresOn: date(18)}, -347},
		{"metrics-sg", "Pine Cloud", "新加坡", "指标采集", 1, 1, 25, assets.Billing{Period: "usage", Currency: "USD", AmountMinor: 480, DueOn: date(32)}, 0},
		{"db-sh-01", "云栈", "上海", "主数据库", 4, 8, 160, assets.Billing{Period: "yearly", Currency: "CNY", AmountMinor: 81600, DueOn: date(89), ExpiresOn: date(96)}, -276},
		{"lab-ams", "Northstar", "阿姆斯特丹", "测试环境", 1, 1, 20, assets.Billing{Period: "free", Currency: "USD"}, 0},
	}
	for i, node := range nodes {
		server := assets.Server{
			Name: node.name, Provider: node.provider, Region: node.region, Purpose: node.purpose,
			CPU: node.cores, MemoryMB: node.ramGB * 1024, DiskGB: node.diskGB, OS: "Debian 13",
			Status: "active", SSHPort: 22, SSHUser: "ops", Billing: node.billing,
			Addresses: []assets.Address{
				{Label: "IPv4", Value: fmt.Sprintf("192.0.2.%d", i+10)},
				{Label: "IPv6", Value: fmt.Sprintf("2001:db8::%d", i+10)},
			},
			Tags: []string{"示例", node.purpose},
		}
		saved, err := store.Save(ctx, server, true)
		if err != nil {
			return err
		}
		if node.lastPaid != 0 {
			payment := assets.Payment{
				ServerID: saved.ID, AmountMinor: node.billing.AmountMinor, Currency: node.billing.Currency,
				PaidOn: date(node.lastPaid), NextDueOn: node.billing.DueOn, ExpiresOn: node.billing.ExpiresOn,
				Note: "示例账单",
			}
			if err := store.RecordPayment(ctx, assets.PaymentEntry{Payment: payment}); err != nil {
				return err
			}
		}
	}
	return nil
}
