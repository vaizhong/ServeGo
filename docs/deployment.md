# 部署和维护

[项目首页](../README.md) · [表格与日历](transfer.md) · [安全说明](../SECURITY.md)

## 单文件部署

下载对应操作系统和 CPU 架构的包后，先用发布时提供的 `SHA256SUMS` 核对压缩包。Linux 可使用 `sha256sum`，macOS 使用 `shasum -a 256`，PowerShell 使用 `Get-FileHash -Algorithm SHA256`。校验和用于发现传输损坏，请另外确认下载来源可信。

在专用工作目录中用独立的非特权用户运行，保证该目录在重启和更新时不被删除。以下示例假设同机的 HTTPS 反向代理将流量转发到 `127.0.0.1:18880`。

```sh
./servego version
./servego init
./servego serve --origin https://servego.example.net
```

将示例地址换成自己在私网使用的实际来源。首次运行 `init` 会在终端打印一次性初始化码。打开配置的 HTTPS 地址，输入该码并设置管理员。初始化码丢失且未建号时运行 `./servego setup-token`，原码随即失效。管理员已创建时，不能通过它重设登录密码。请保管好管理员密码。

只在本机使用 HTTP 时，可用下列命令代替上面的 `serve` 命令。此选项只接受回环监听和回环来源。使用相同目录再次启动会继续使用原台账。试用命令 `demo` 与这个持久化实例相互独立。

```sh
./servego serve --dev-http --origin http://127.0.0.1:18880
```

在 Windows 使用 PowerShell 时，程序名写作 `.\servego.exe`。数据库和密钥路径默认相对于**进程的工作目录**。如需将其放在不同位置，初始化、启动和维护命令必须使用相同的 `--data-dir`、`--key-file` 或对应环境变量。

## Docker 部署

在完整源码的根目录运行以下命令。容器部署依赖 Docker Compose 和现有的私网 HTTPS 入口。发布端口使用回环地址，[Docker 端口文档](https://docs.docker.com/engine/network/port-publishing/) 说明了不同版本和网络模式下的行为。

```sh
cp .env.example .env
# 编辑 .env，将 SERVEGO_ORIGIN 设置为实际 HTTPS 访问来源，不含末尾斜杠。
docker compose --profile setup run --build --rm init
docker compose up -d --no-build servego
docker compose ps
```

`init` 是一次性初始化任务，不是常驻服务。它创建数据库和独立的随机凭据密钥，输出一次性初始化码，并设置容器用户 UID 10001 的权限。已有密钥或数据库时会拒绝重新初始化，避免误覆盖。遗失初始化码时执行 `docker compose run --rm --no-deps servego setup-token`。

应用只发布到宿主机 `127.0.0.1:18880`。优先使用现有私有网络与 HTTPS 入口。例如宿主机运行 [Tailscale Serve](https://tailscale.com/docs/reference/tailscale-cli/serve)，把本机 18880 端口代理给自己的 tailnet，并限制可访问的设备。`SERVEGO_ORIGIN` 必须与浏览器来源完全一致。HTTPS 在可信的本机代理终止，应用使用 Secure Cookie，生产环境不启用 HTTP 开关。

```sh
tailscale serve --bg http://127.0.0.1:18880
```

确认 Tailscale 输出的 HTTPS 地址与 `.env` 一致。Tailscale 属于可选访问层，应用本身不需要云服务；完全自管网络可使用 WireGuard 与自己的 HTTPS 反向代理。

入口仅向自己的私网设备开放，并在 VPN 身份提供方启用多因素认证（[Tailscale 配置说明](https://tailscale.com/docs/multifactor-auth)）。应用保留单管理员密码登录；不要启用公网转发。后端端口保持回环发布，避免绕过私网入口。

**反向代理来源设置：**默认忽略所有转发头，只按 TCP 来源限流。如果使用 HTTPS 反向代理，在 `.env` 中设置 `SERVEGO_TRUSTED_PROXIES` 为应用实际看到的代理 IP/CIDR，例如 `172.18.0.1/32`，然后执行 `docker compose up -d --no-build --force-recreate servego`。Docker 网关可通过 `docker inspect "$(docker compose ps -q servego)" --format '{{range .NetworkSettings.Networks}}{{.Gateway}}{{end}}'` 辅助确认，实际来源见失败登录日志；直接运行二进制时，本机代理通常为 `127.0.0.1/32,::1/128`。不信任整个局域网或 VPN 网段。

代理必须覆盖或追加真实客户端的 `X-Forwarded-For`，应用从右向左读取可信链，遇到第一个非可信地址即停止。每个来源连续失败 5 次限制 5 分钟，重启保留限制；重新验证密码按会话单独计数，不受登录失败计数影响。失败登录只记录来源和原因，不记录密码或初始化码。首次部署应核对日志中的来源随实际访问设备变化。

## 配置速查

| 环境变量 | 二进制默认值 | Compose 中的用途 |
| --- | --- | --- |
| `SERVEGO_ORIGIN` | 必填 | 填浏览器看到的 HTTPS 来源，包含非默认端口，结尾不加斜杠 |
| `SERVEGO_LISTEN` | `127.0.0.1:18880` | 容器内监听 `0.0.0.0:8080`，宿主机发布 `127.0.0.1:18880` |
| `SERVEGO_TIMEZONE` | `Asia/Singapore` | 决定付款、提醒和每日备份的日历日期 |
| `SERVEGO_DATA_DIR` / `SERVEGO_KEY_FILE` | `.local/data` / `.local/secrets/master.key` | 容器内固定为 `/data` 和 `/keys/master.key` |
| `SERVEGO_DATA_PATH` / `SERVEGO_KEYS_PATH` | 仅 Compose 使用 | 设置宿主机目录，默认 `./data` 和 `./secrets` |
| `SERVEGO_TRUSTED_PROXIES` | 空 | 只列出应用直接信任的反向代理 IP 或 CIDR |
| `SERVEGO_BACKUP_PASSWORD_FILE` | 空 | 非空时启用自动备份，使用容器内可读文件路径 |

## 凭据和密钥

默认数据库位于 `.local/data/servego.db`，凭据密钥位于 `.local/secrets/master.key`。Docker 下对应宿主机 `data/` 与 `secrets/`。这些目录均被 Git 和镜像构建排除。

- 登录密码使用 Argon2id（64 MiB、3 次、并行度 1）哈希。
- 凭据使用独立随机 256 位密钥及 AES-GCM；由 Go 标准库生成随机 nonce，认证附加数据绑定凭据 ID 与类型。
- 数据库只保存密文与密钥标识，不保存数据密钥；通知地址也加密保存。启动时验证数据库与密钥是否对应。
- 密钥通过文件读取，不要写入源码、镜像、环境变量或数据库，也不要与数据库一起作为明文归档上传。
- 此方案保护数据库或备份单独泄露的场景。应用和宿主机在运行时可以访问密钥，不属于零知识密码库。
- **原始密钥丢失后，已有凭据无法恢复。请单独安全备份。** Windows 部署时使用 NTFS ACL 限制数据及密钥目录访问；Linux 初始化会设置目录 0700、密钥 0600。

需要更换密钥时，先备份并停止服务，在终端运行离线轮换：

```sh
docker compose stop servego
docker compose run --rm --no-deps servego rotate-key --output-dir /data/rotated
```

输出目录必须不存在。新目录包含 `data/servego.db` 与 `secrets/master.key`；所有凭据和敏感配置在事务内重新加密，旧会话清除。原数据与密钥保持原样，失败时不要使用未完成的输出目录。不要在服务写入期间执行轮换。

对默认目录，上述命令成功后，在 `.env` 设置 `SERVEGO_DATA_PATH=./data/rotated/data` 和 `SERVEGO_KEYS_PATH=./data/rotated/secrets`。若启用了自动备份，先把原 `secrets/backup-password` 复制到新的密钥目录，并保持 UID/GID 10001、0600 权限。执行 `docker compose up -d --no-build servego`，登录检查资产、账单及凭据。确认后单独备份新密钥；历史备份仍需旧密钥。切换失败可停机后将这两项路径改回原值。

## 备份与恢复

网页设置中可以下载 `.sgb` 加密备份。备份使用独立密码、Argon2id 和 AES-GCM，包含 SQLite 一致性快照与版本化封装，不包含原始凭据密钥。首版备份数据库大小上限为 24 MiB。

也可以在二进制所在目录执行以下 PowerShell 命令，密码通过隐藏输入读取。Linux 与 macOS 请将程序名替换为 `./servego`。

```powershell
.\servego.exe backup --backup .local/servego-backup.sgb
```

恢复到**不存在数据库的新目录**，不覆盖正在使用的数据库：

```powershell
# 先停止原服务，保留旧数据目录。
.\servego.exe restore --backup .local/servego-backup.sgb --data-dir .local/restored --key-file .local/secrets/master.key
.\servego.exe serve --data-dir .local/restored --dev-http --origin http://127.0.0.1:18880
```

恢复会核对密钥、检查数据库完整性，并删除旧会话。登录后检查资产、付款记录，再重新验证身份确认凭据可读。导出与恢复命令都支持 `--password-file`，用于自动化时应提供权限受限的密码文件。

启用每日自动备份：创建仅服务用户可读的备份密码文件，设置 `SERVEGO_BACKUP_PASSWORD_FILE` 为该文件路径，然后重启。Docker 可放在 `secrets/backup-password`，在 `.env` 中设置 `/keys/backup-password`。服务启动及每小时检查一次，当天没有快照时生成，保留最近 7 份；错误写入服务日志。请将加密备份复制到另一台设备，并单独保存凭据密钥与备份密码。本地备份不能覆盖宿主机损坏场景。

## 通知行为

在设置中保存 HTTPS Webhook，显式启用后才会发送。仅支持公网 HTTPS 的 443 端口；拒绝本机、内网、链路本地、共享地址与保留地址，不允许重定向。每次新建连接校验全部 DNS 结果，并直接连接已校验 IP，保持正常的证书和主机名校验。通知请求不使用环境代理。私有通知接收器和解析为代理假 IP 的 DNS 不受支持。支持通用 JSON POST，不默认兼容需要自定义签名格式的厂商机器人。

```json
{
  "source": "servego",
  "event": "server.renewal",
  "data": {
    "server_id": "...",
    "name": "SG-01",
    "kind": "renewal",
    "due_on": "2027-01-01",
    "days": 7,
    "auto_renew": false,
    "currency": "USD",
    "amount_minor": 1200
  }
}
```

按配置时区计算日历日期。付款与到期相同时合并为一个续费事项，否则分别提醒。重启漏过节点时，发送当前最近的已到提醒节点；逾期事项使用到期节点补查。唯一键包含服务器、类型、日期、节点与渠道。每个节点失败最多尝试 3 次，间隔至少 5 分钟，接收方返回 2xx 视为成功。网络超时可能产生重复，接收方可按这些字段去重；系统不承诺跨网络“恰好一次”。归档资产停止调度。

## 数据规则

- 日期使用 `YYYY-MM-DD`，不把日历日期转成浏览器本地午夜；服务时区默认 `Asia/Singapore`。
- 金额存整数最小货币单位；支持 CNY、USD、EUR、GBP、JPY、HKD、SGD、AUD、CAD，JPY 无小数位。
- 预算只包含使用中的资产。年化金额根据账期折算，再汇总计算月均；按量费用使用手工填写的月预算。实际已付来自手工登记的付款记录，保留归档资产的付款历史。
- SQLite 使用本机磁盘、WAL、外键约束与版本化迁移；不要将运行中的数据库放在 NFS 等网络文件系统上。

## 升级与回退

1. 用当前版本下载加密备份，核对对应的密钥和独立备份密码可用。先在隔离目录做一次恢复演练。启用了 Webhook 的恢复副本可能继续发送通知，请在断网的验证环境中检查。
2. 停止原服务，保留原文件、数据目录和密钥目录。升级二进制时只替换程序文件，不要重新初始化。Compose 部署在更新源码后运行 `docker compose build servego`，再运行 `docker compose up -d --no-build servego`。
3. 检查 `/healthz`、登录、在用资产数、付款和到期日期以及凭据读取。SQLite 迁移在启动时运行。如需回退，停机后用旧版本和对应的升级前备份在新目录恢复，切勿用旧程序直接写入已迁移的新库。回退前另存升级后的新增记录。

## 常见问题

- **提示请求来源不受信任**。比较浏览器地址栏与 `SERVEGO_ORIGIN` 的协议、主机、端口，检查代理有无重写 `Origin`。更改 Compose 配置后需要重建容器。
- **提示数据库与密钥不匹配**。停止服务，找回属于该库的原始密钥。不要删除旧数据或重新初始化。
- **手机能打开页面却无法登录**。生产 Cookie 要求 HTTPS。确认使用的是 HTTPS 入口，浏览器允许当前站点写入 Cookie。
- **网页显示日期但没收到通知**。检查时区、资产状态、Webhook 是否启用，以及接收端能否从容器解析和访问。通知记录中的失败不会自动改变资产的续费状态。
