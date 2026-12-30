# 参与 ServeGo

欢迎用中文或英文提交改进。请先阅读[产品范围与使用场景](docs/product.md)，安全问题按[私密报告流程](SECURITY.md)处理。只有虚构数据适合进入公开的 Issue、测试和截图。

## 从源码启动

需要 Go 1.26.12 或兼容的新版本、Node.js 22.12+ 和 npm。在源码根目录运行以下命令。Go 会嵌入 `web/dist`，所以首次编译前先构建前端。

```sh
npm ci --prefix web
npm run build --prefix web
go run ./cmd/servego demo
```

在终端找到临时密码，用浏览器打开 <http://127.0.0.1:18881>。也可运行 `go run ./cmd/servego demo --port 18882`。试用模式可添加和修改资产、核对提醒和登记付款。它不会读正式数据目录、重用正式密钥或持久化改动。

前端热更新需要独立的开发数据库。首次执行下面的 `init`，记录初始化码。此后开发只运行第二条命令。不要把示例路径换成自己的正式库。

```sh
go run ./cmd/servego init --data-dir .local/dev/data --key-file .local/dev/keys/master.key
go run ./cmd/servego serve --data-dir .local/dev/data --key-file .local/dev/keys/master.key --dev-http --origin http://127.0.0.1:5173
```

在另一个终端执行 `npm run dev --prefix web`，访问 <http://127.0.0.1:5173>。Vite 把 `/api` 代理到本机 18880。请确保两个端口均未被占用。不要在提交中包含 `.local/`、`.env`、实际地址或导出数据。

## 代码放在哪里

| 目录 | 职责 |
| --- | --- |
| `cmd/servego` | CLI、启动、演示数据、备份任务和离线密钥轮换 |
| `internal/assets` | 资产、账期和付款事务，批量导入的校验与判重 |
| `internal/database` | SQLite 连接、版本化 SQL 迁移与审计 |
| `internal/httpapi` | 路由、认证与来源校验、输入输出字段 |
| `internal/identity`、`internal/secure`、`internal/vault` | 身份、密码处理和凭据加密 |
| `internal/reminders`、`internal/backup` | 提醒调度、Webhook 传输和加密快照 |
| `web/src/components` | Vue 视图、对话框和可复用表单 |
| `web/src/*.ts`、`web/tests` | 领域计算、格式转换、接口和对应单元测试 |

保持领域逻辑和展示分离。金额使用最小货币单位的整数，日历日期使用 `YYYY-MM-DD`。同一事务提交资产、账期和操作记录。已有迁移保持不变，需要变更时新增编号 SQL。不要为单个服务商引入通用插件框架或在无法识别输入时静默猜测费用。

## 按改动选择验证

- Go 文件运行 `gofmt`，只执行涉及的包和用例。导入可用 `go test -run 'TestImport|TestInventoryImportBoundary' ./internal/assets ./internal/httpapi`。试用模式可用 `go test -run TestDemoIsolation ./cmd/servego`。
- 前端逻辑用 `node --experimental-strip-types --test web/tests/inventoryCsv.test.ts` 等对应文件。Vue 组件用 `npm run check --prefix web`，界面改动请核对窄屏、键盘操作与空数据状态。
- 调整打包或嵌入资源时运行 `npm run build --prefix web` 和 `go build -o .local/servego ./cmd/servego`。容器变更用 `docker compose --env-file .env.example --profile setup config --quiet` 检查，再在隔离目录中初始化。
- 变更依赖时同步锁文件。先运行 `go mod download` 和 `npm ci --prefix web`，再运行 `node scripts/notices.mjs`，核对许可证和新增运行时依赖。
- 日常不反复跑全量回归。标签构建进行一次跨模块验证。打包步骤见[发行手册](docs/releasing.md)。

## 提交改动

一个 PR 聚焦一个问题，解释行为变化、验证命令和结果。涉及持久化或部署时写明升级与回退方式。界面截图可用 `servego demo` 获取。请只提交自己有权以项目 [MIT 许可证](LICENSE) 提供的代码与素材。

English contributions are welcome. Use synthetic examples, keep patches focused, and describe the affected behavior and checks. Run the commands above from the repository root. Please report vulnerabilities privately using [SECURITY.md](SECURITY.md).
