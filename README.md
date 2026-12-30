<p align="center">
  <img src="web/public/servego.svg" width="68" alt="ServeGo" />
</p>

<h1 align="center">ServeGo</h1>

<p align="center">个人自托管的 VPS 资产与续费台账</p>
<p align="center">
  <a href="README.en.md">English</a> ·
  <a href="docs/transfer.md">表格迁移</a> ·
  <a href="docs/deployment.md">部署与恢复</a> ·
  <a href="CONTRIBUTING.md">参与开发</a> ·
  <a href="LICENSE">MIT</a>
</p>

一台机器 28 日付款，次月 1 日才到期。ServeGo 分开记录这两个日期，把最近一次实际付款放在旁边，方便你核对服务商账单。适合一个人管理几台到几十台分散在不同服务商的 VPS。

Go 单文件，内嵌 Vue 3 界面，SQLite 本地存储。无需在受管机器安装探针，无需服务商 API 密钥。当前界面为简体中文。

![ServeGo 试用实例，资产表按日期排序，下方按原币汇总成本](docs/images/inventory.png)

## 先试用，后建账

**已有可执行文件**时，在解压目录打开终端，Linux 与 macOS 执行 `./servego demo`，Windows PowerShell 执行 `.\servego.exe demo`。

**从源码试用**时，需要 Go 1.26.12 或兼容的新版本、Node.js 22.12+ 和 npm。在源码根目录执行以下三条命令。

```sh
npm ci --prefix web
npm run build --prefix web
go run ./cmd/servego demo
```

打开 <http://127.0.0.1:18881>，用 `demo` 和终端中的随机临时密码登录。端口被占用时可追加 `--port 18882`。

1. 在「续费提醒」找到 `edge-tokyo`，对照付款日、到期日和上次实付。点「登记付款 → 顺延一个账期」，核对新日期后保存。
2. 在「服务器资产 → 导入 / 导出」选择 [三台示例机器](examples/servers.csv)，核对预览再确认。重新导入同一文件可看到重复行提示。
3. 在「续费提醒」导出日历，或在资产页筛选服务商并下载 CSV。

**试用数据只存在内存里。** 进程结束后，7 台初始示例机器、5 笔初始付款和本次更改均不会保留。试用不访问正式库，禁用凭据操作、外部通知配置、加密备份和改密。请使用虚构信息，已下载的文件仍会保留在设备上。

## 日常使用

| 任务 | 在 ServeGo 中怎么做 |
| --- | --- |
| 录入资产 | 手填、粘贴控制台文字并本地识别，或从 CSV 批量导入。可记录多个 IPv4 / IPv6、标签、用途、配置和服务商。 |
| 核对续费 | 付款和到期同日时合并提醒，日期不同则分别显示。手动登记实付，明确确认下个账期。自动续费标记不会产生虚构账单。 |
| 看清成本 | 月、季、半年、年付、按量月预算和免费分开处理。九种币种按原币汇总，未填费用的资产不计入预算。 |
| 提醒自己 | 查看逾期和近期事项，导出一次性 `.ics` 快照，或启用带发送记录与重试的 HTTPS Webhook。 |
| 保管凭据 | 可选保存密码和 SSH 私钥，敏感操作前重新验密。支持加密备份、离线恢复和密钥轮换。 |

<details>
<summary>查看续费核对、导入预览和手机界面</summary>

![同一页面核对已付金额、付款日和到期日](docs/images/renewals.png)

![导入前检查币种和日期](docs/images/transfer.png)

<img src="docs/images/mobile.png" alt="手机资产页" width="320" />

</details>

## 正式部署

正式实例是单管理员空台账。ServeGo 不执行远程命令，也不会替你向服务商付款。请将入口限制在自己的私网内，使用受信任的 HTTPS 反向代理。

### Docker Compose

在完整源码目录里复制配置，将 `SERVEGO_ORIGIN` 改成浏览器访问的实际 HTTPS 来源，不要带路径或末尾斜杠。

```sh
cp .env.example .env
# 修改 .env 后，首次安装时运行一次 init
docker compose --profile setup run --build --rm init
docker compose up -d --no-build servego
docker compose ps
```

将私网 HTTPS 入口指向宿主机 `127.0.0.1:18880`。在浏览器输入 `init` 显示的一次性码并创建管理员。已有实例升级时无需再次初始化。

### 单文件

使用发行包里的程序，或在构建前端后执行 `go build ./cmd/servego`。下面的地址需换成自己的 HTTPS 来源。

```sh
./servego init
./servego serve --origin https://servego.example.net
```

首次建号后请分别备份数据库和原始密钥。默认密钥路径为 `.local/secrets/master.key`，Compose 默认放在 `secrets/master.key`。**加密备份不含原始密钥，丢失密钥将无法恢复对应凭据。** 名称、IP 和普通备注等资产字段在数据库内可读，CSV 和日历同样是明文。

[部署、仅本机 HTTP、配置项、升级与恢复](docs/deployment.md) · [CSV 字段和日历行为](docs/transfer.md) · [安全边界](SECURITY.md)

## 项目与社区

- [产品设计与市场调研](docs/product.md)记录用户场景、同类工具和首版取舍。
- [贡献指南](CONTRIBUTING.md)包含本地开发、模块划分与针对性检查。报告问题请用虚构数据，安全问题请[私下报告](SECURITY.md)。
- [更新记录](CHANGELOG.md) · [发行手册](docs/releasing.md) · [历史部署验证](docs/security-validation.md)
- 项目采用 [MIT 许可证](LICENSE)。第三方组件保留各自许可证，见[第三方声明](THIRD_PARTY_NOTICES.txt)。
