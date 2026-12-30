package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"golang.org/x/term"

	"servego/internal/assets"
	"servego/internal/backup"
	"servego/internal/database"
	"servego/internal/httpapi"
	"servego/internal/identity"
	"servego/internal/reminders"
	"servego/internal/secure"
	"servego/internal/vault"
	webassets "servego/web"
)

var version = "dev"

func main() {
	if err := run(); err != nil && !errors.Is(err, flag.ErrHelp) {
		slog.Error("servego stopped", "error", err)
		os.Exit(1)
	}
}

func env(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}

func run() error {
	command := "serve"
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "--version" || !strings.HasPrefix(args[0], "-")) {
		command = args[0]
		args = args[1:]
	}
	switch command {
	case "version", "--version":
		if len(args) != 0 {
			return errors.New("用法：servego version")
		}
		fmt.Printf("ServeGo %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
		return nil
	case "demo":
		return runDemo(args)
	case "init", "serve", "backup", "restore", "setup-token", "rotate-key":
	default:
		return fmt.Errorf("未知命令 %q，请运行 servego --help", command)
	}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), `用法：servego <命令> [参数]
  demo          在本机试用临时示例台账
  init          初始化数据库和密钥
  serve         启动服务（默认）
  setup-token   重新生成一次性初始化码
  backup        导出加密备份
  restore       在新目录恢复备份
  rotate-key    离线轮换密钥
  version       显示版本和运行平台

参数：`)
		flags.PrintDefaults()
	}
	dataDir := flags.String("data-dir", env("SERVEGO_DATA_DIR", ".local/data"), "数据库目录")
	keyPath := flags.String("key-file", env("SERVEGO_KEY_FILE", ".local/secrets/master.key"), "32 字节凭据密钥文件")
	listen := flags.String("listen", env("SERVEGO_LISTEN", "127.0.0.1:18880"), "监听地址")
	origin := flags.String("origin", env("SERVEGO_ORIGIN", ""), "浏览器访问来源，例如 https://servego.example.ts.net")
	devHTTP := flags.Bool("dev-http", env("SERVEGO_DEV_HTTP", "") == "1", "仅本机开发允许 HTTP")
	zone := flags.String("timezone", env("SERVEGO_TIMEZONE", "Asia/Singapore"), "账期时区")
	backupFile := flags.String("backup", "", "导入/导出的备份文件")
	passwordFile := flags.String("password-file", "", "备份密码文件；不提供时在终端隐藏输入")
	owner := flags.Int("owner", -1, "init 时设置目录与密钥所有者 UID（容器初始化）")
	trustedProxy := flags.String("trusted-proxies", env("SERVEGO_TRUSTED_PROXIES", ""), "可信反向代理 IP/CIDR，逗号分隔；默认不信任转发头")
	outputDir := flags.String("output-dir", "", "rotate-key 输出到不存在的新目录")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("不支持的位置参数")
	}
	if command == "init" {
		return initialize(*dataDir, *keyPath, *owner)
	}
	key, err := os.ReadFile(*keyPath)
	if err != nil {
		return fmt.Errorf("读取凭据密钥失败，请先执行 init: %w", err)
	}
	cipher, err := secure.NewVault(key)
	if err != nil {
		return err
	}
	dbPath := filepath.Join(*dataDir, "servego.db")
	if command == "restore" {
		if *backupFile == "" {
			return errors.New("restore 需要 --backup 文件路径")
		}
		body, err := os.ReadFile(*backupFile)
		if err != nil {
			return err
		}
		password, err := readPassword(*passwordFile)
		if err != nil {
			return err
		}
		payload, err := backup.Decode(body, password)
		if err != nil {
			return err
		}
		if err = backup.Restore(payload, dbPath, cipher.ID); err != nil {
			return err
		}
		slog.Info("备份已恢复，旧会话已清除", "database", dbPath)
		return nil
	}
	db, err := database.Open(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	if err = database.VerifyKey(db, cipher.ID); err != nil {
		return err
	}
	if command == "setup-token" {
		return printSetupToken(&identity.Service{DB: db})
	}
	if command == "rotate-key" {
		if *outputDir == "" {
			return errors.New("rotate-key 需要 --output-dir 新目录")
		}
		return rotateKey(context.Background(), db, cipher, *outputDir, *owner)
	}
	if command == "backup" {
		if *backupFile == "" {
			return errors.New("backup 需要 --backup 输出路径")
		}
		password, err := readPassword(*passwordFile)
		if err != nil {
			return err
		}
		body, err := backup.Export(context.Background(), db, cipher.ID, password)
		if err != nil {
			return err
		}
		return writeExclusive(*backupFile, body)
	}
	location, err := time.LoadLocation(*zone)
	if err != nil {
		return err
	}
	u, err := url.Parse(*origin)
	if err != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("请设置 SERVEGO_ORIGIN 为完整访问来源（不含路径）")
	}
	if *devHTTP {
		host, _, err := net.SplitHostPort(*listen)
		if err != nil {
			return err
		}
		ip := net.ParseIP(host)
		originIP := net.ParseIP(u.Hostname())
		if u.Scheme != "http" || ip == nil || !ip.IsLoopback() || (u.Hostname() != "localhost" && (originIP == nil || !originIP.IsLoopback())) {
			return errors.New("开发 HTTP 仅允许本机回环监听和来源")
		}
	} else if u.Scheme != "https" {
		return errors.New("生产模式要求 HTTPS 来源")
	}
	trusted, err := httpapi.ParseTrustedProxies(*trustedProxy)
	if err != nil {
		return err
	}
	api := newAPI(db, cipher, location, *origin)
	api.SecureCookie = !*devHTTP
	api.TrustedProxies = trusted
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	backupPasswordPath := env("SERVEGO_BACKUP_PASSWORD_FILE", "")
	var autoPassword string
	if backupPasswordPath != "" {
		autoPassword, err = readPassword(backupPasswordPath)
		if err != nil {
			return err
		}
	}
	api.AutomaticBackup = autoPassword != ""
	listener, err := net.Listen("tcp", *listen)
	if err != nil {
		return err
	}
	go api.Reminders.Run(ctx)
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			if _, err := db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at<? OR last_seen<?", time.Now().Unix(), time.Now().Unix()-1800); err != nil && ctx.Err() == nil {
				slog.Error("session cleanup failed", "error", err)
			}
			if autoPassword != "" {
				if err := dailyBackup(ctx, *dataDir, location, func(ctx context.Context) ([]byte, error) { return backup.Export(ctx, db, cipher.ID, autoPassword) }); err != nil && ctx.Err() == nil {
					slog.Error("automatic backup failed", "error", err)
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return serveHTTP(ctx, listener, api)
}

func newAPI(db *sql.DB, cipher *secure.Vault, location *time.Location, origin string) *httpapi.API {
	store := assets.Store{DB: db}
	secrets := vault.Service{DB: db, Cipher: cipher}
	checker := &reminders.Service{DB: db, Assets: store, Vault: secrets, Location: location, Client: reminders.NewWebhookClient()}
	return &httpapi.API{
		DB: db, Assets: store, Vault: secrets, Identity: &identity.Service{DB: db},
		Reminders: checker, Origin: origin, Location: location, Version: version,
	}
}

func serveHTTP(ctx context.Context, listener net.Listener, api *httpapi.API) error {
	static, err := fs.Sub(webassets.Files, "dist")
	if err != nil {
		listener.Close()
		return err
	}
	server := &http.Server{
		Handler: api.Handler(static), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 60 * time.Second,
		IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10,
	}
	stopped := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownCtx, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		stopped <- server.Shutdown(shutdownCtx)
	}()
	slog.Info("ServeGo started", "version", version, "listen", listener.Addr().String(), "origin", api.Origin, "timezone", api.Location, "demo", api.Demo)
	if err = server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return <-stopped
}

func initialize(dataDir, keyPath string, owner int) error {
	if _, err := os.Stat(filepath.Join(dataDir, "servego.db")); err == nil {
		return errors.New("数据目录已有数据库，不能重新初始化密钥")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, dir := range []string{dataDir, filepath.Dir(keyPath)} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		// Docker creates empty volume roots as 0755; enforce the intended privacy.
		if err := os.Chmod(dir, 0700); err != nil {
			return err
		}
		if runtime.GOOS != "windows" && owner >= 0 {
			if err := os.Chown(dir, owner, owner); err != nil {
				return err
			}
		}
	}
	if err := writeExclusive(keyPath, secure.Random(32)); err != nil {
		return err
	}
	if runtime.GOOS != "windows" && owner >= 0 {
		if err := os.Chown(keyPath, owner, owner); err != nil {
			return err
		}
	}
	db, err := database.Open(filepath.Join(dataDir, "servego.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return err
	}
	cipher, err := secure.NewVault(key)
	if err != nil {
		return err
	}
	if err = database.VerifyKey(db, cipher.ID); err != nil {
		return err
	}
	if err = printSetupToken(&identity.Service{DB: db}); err != nil {
		return err
	}
	if err = db.Close(); err != nil {
		return err
	}
	if runtime.GOOS != "windows" && owner >= 0 {
		if err = os.Chown(filepath.Join(dataDir, "servego.db"), owner, owner); err != nil {
			return err
		}
	}
	slog.Info("初始化完成，请单独安全备份密钥文件", "key_file", keyPath)
	return nil
}
func readPassword(path string) (string, error) {
	var body []byte
	var err error
	if path != "" {
		body, err = os.ReadFile(path)
	} else {
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return "", errors.New("请使用交互终端或提供 --password-file")
		}
		fmt.Fprint(os.Stderr, "备份密码：")
		body, err = term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
	}
	if err != nil {
		return "", err
	}
	password := strings.TrimRight(string(body), "\r\n")
	if len(password) < 12 || len(password) > 256 {
		return "", errors.New("备份密码需 12–256 字节")
	}
	return password, nil
}
func writeExclusive(path string, body []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	complete := false
	defer func() {
		file.Close()
		if !complete {
			_ = os.Remove(path)
		}
	}()
	if _, err = file.Write(body); err != nil {
		return err
	}
	if err = file.Sync(); err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	complete = true
	return nil
}
func dailyBackup(ctx context.Context, dataDir string, location *time.Location, export func(context.Context) ([]byte, error)) error {
	dir := filepath.Join(dataDir, "backups")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(dir, time.Now().In(location).Format("2006-01-02")+".sgb")
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	body, err := export(ctx)
	if err != nil {
		return err
	}
	if err = writeExclusive(path, body); err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(dir, "????-??-??.sgb"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	for len(files) > 7 {
		if err = os.Remove(files[0]); err != nil {
			return err
		}
		files = files[1:]
	}
	slog.Info("daily encrypted backup saved", "path", path)
	return nil
}
