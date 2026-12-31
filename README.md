<p align="center">
  <img src="web/public/servego.svg" width="68" height="68" alt="ServeGo" />
</p>

<h1 align="center">ServeGo</h1>

<p align="center"><strong>个人自托管的 VPS 资产与续费台账</strong></p>

<p align="center">
  <a href="https://github.com/vaizhong/ServeGo/releases"><img alt="版本列表（含预发布版）" src="https://img.shields.io/github/v/release/vaizhong/ServeGo?include_prereleases&amp;label=release&amp;color=0B625C&amp;logo=github" /></a>
  <a href="https://github.com/vaizhong/ServeGo/actions/workflows/checks.yml"><img alt="主分支构建和测试" src="https://github.com/vaizhong/ServeGo/actions/workflows/checks.yml/badge.svg?branch=main" /></a>
  <a href="https://github.com/vaizhong/ServeGo/blob/main/go.mod"><img alt="Go 版本" src="https://img.shields.io/github/go-mod/go-version/vaizhong/ServeGo?logo=go&amp;logoColor=white&amp;color=007D9C" /></a>
  <a href="#docker"><img alt="Docker Compose" src="https://img.shields.io/badge/Docker-Compose-2563EB?logo=docker&amp;logoColor=white" /></a>
  <a href="LICENSE"><img alt="MIT 许可证" src="https://img.shields.io/github/license/vaizhong/ServeGo?color=0B625C" /></a>
</p>

<p align="center">
  <strong>简体中文</strong> · <a href="README.en.md">English</a><br />
  <a href="#download">下载</a> ·
  <a href="#demo">试用</a> ·
  <a href="#docker">Docker 一键部署</a> ·
  <a href="#guides">文档</a>
</p>

28 日要付款，服务到次月 1 日才结束。ServeGo 分开记录这两个日期，并显示最近一次实付，方便你在同一页面核对多家服务商的账单。

一个 Go 程序内置 Vue 3 中文界面，数据保存在本机 SQLite。无需安装探针或提供服务商 API 密钥。

<picture>
  <source media="(max-width: 520px)" srcset="docs/images/mobile.png" />
  <img src="docs/images/inventory.png" alt="ServeGo 资产清单，按日期查看每台 VPS 的月均费用、付款日和到期日，并直接登记付款" />
</picture>

上图为 `main` 开发版。[试用新版资产页](#inventory-preview) · [从源码运行](#source)。下方安装包和一键部署仍使用 `v0.1.0-rc.2`。

<a name="download"></a>

## 各平台下载

[v0.1.0-rc.2 · 预发布版](https://github.com/vaizhong/ServeGo/releases/tag/v0.1.0-rc.2) · [源码与 Docker Compose](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/servego_0.1.0-rc.2_source.zip) · [SHA256SUMS](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/SHA256SUMS) · [全部版本](https://github.com/vaizhong/ServeGo/releases)

| 平台 | x64 | ARM64 |
| --- | --- | --- |
| Windows | [Windows x64 · ZIP](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/servego_0.1.0-rc.2_windows_amd64.zip) | — |
| Linux | [Linux x64 · tar.gz](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/servego_0.1.0-rc.2_linux_amd64.tar.gz) | [Linux ARM64 · tar.gz](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/servego_0.1.0-rc.2_linux_arm64.tar.gz) |
| macOS | [Intel Mac · tar.gz](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/servego_0.1.0-rc.2_darwin_amd64.tar.gz) | [Apple Silicon · tar.gz](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/servego_0.1.0-rc.2_darwin_arm64.tar.gz) |

各平台包内含可执行文件、示例 CSV 和使用手册。解压前请[核对 SHA-256](docs/releasing.md)。程序尚未签名，macOS 包未做公证或实机验证。

**从 RC1 升级**　先[备份并核对原始密钥](docs/deployment.md#升级与回退)。单文件部署请停服后替换可执行文件，保留原有工作目录和启动参数。Docker 用户见[升级步骤](#docker-upgrade)。RC2 没有新增数据库迁移，已有实例无需再次运行 `init`。

<a name="demo"></a>

## 本机试用

解压后，在程序所在目录打开终端。Windows PowerShell 运行 `.\servego.exe demo`，Linux 和 macOS 运行 `./servego demo`。

打开 <http://127.0.0.1:18881>，用 `demo` 和终端中的随机临时密码登录。端口占用时，在命令末尾加 `--port 18882` 并改用新端口访问。

1. 在「续费提醒」找到 `edge-tokyo`，对照上次实付、付款日和到期日。点「登记付款 → 顺延一个账期」，核对新日期后保存。
2. 在「服务器资产 → 导入 / 导出」选择包内的 [examples/servers.csv](examples/servers.csv)，预览三台机器。确认后再导入一次，查看重复行提示。
3. 打开「续费提醒 → 续费月历」，点击「查看付款明细」找到刚才登记的付款。月历按原币分别汇总计划和实付，导出 `.ics` 时只包含提醒。

**试用数据仅保存在内存中。** 按 `Ctrl+C` 退出，7 台示例机器、5 笔示例付款和你的更改都会清空。试用不读取正式库，禁用凭据写入、外部通知配置、加密备份和改密。请使用虚构信息，下载的文件会保留在设备上。

<a name="docker"></a>

## Docker 一键部署

**首次安装**会在本机从 `v0.1.0-rc.2` 源码构建镜像，创建一份可持久保存的单管理员台账。宿主机只需 Git、Bash 和支持 `docker compose up --wait` 的 Docker Compose，无需安装 Go 和 Node.js。

1. 在宿主机上准备受信任的私网 HTTPS 入口，将请求反向代理到 `http://127.0.0.1:18880`。只想在本机体验时可先用[试用模式](#demo)。
2. 在可写且没有 `servego` 子目录的位置，**将下面整段复制到 Bash**。出现 `HTTPS URL >` 时输入浏览器实际访问的地址，例如 `https://vps.example.net`。若有非默认端口请带上端口，不要带路径或末尾斜杠。

```bash
(
  set -e
  version=v0.1.0-rc.2
  read -rp 'HTTPS URL > ' origin
  [[ $origin =~ ^https://[^/[:space:]?#@]+$ ]] || { echo 'Expected https://host[:port]'; exit 1; }

  git clone --depth 1 --branch "$version" https://github.com/vaizhong/ServeGo.git servego
  cd servego
  printf 'SERVEGO_ORIGIN=%s\n' "$origin" > .env
  docker compose build --build-arg VERSION="$version" servego
  code=$(docker compose --profile setup run --rm -T --pull never init)
  docker compose up -d --no-build --wait servego
  printf '\nURL  %s\nSetup code  %s\n' "$origin" "$code"
)
```

3. 等待健康检查通过，打开终端末尾的 `URL`，用 `Setup code` 创建唯一管理员。请勿分享这段一次性码。宿主机的 `18880` 端口只供本机反向代理使用。

> [!IMPORTANT]
> **已有实例不要重跑首次安装。** 数据库在 `servego/data/`，原始密钥在 `servego/secrets/master.key`。请分别保管加密备份、备份密码和原始密钥。备份文件不包含密钥。

<a name="docker-upgrade"></a>

<details>
<summary>从 RC1 升级已有的 Docker 实例</summary>

如果最初使用上方 Git 克隆方式部署，先完成备份，再在原来的 `servego` 仓库目录中执行。保留 `.env`、数据目录和密钥目录。服务会在新镜像构建完成后重启。

```bash
(
  set -e
  version=v0.1.0-rc.2
  git fetch --depth 1 origin tag "$version"
  git checkout --detach "$version"
  docker compose build --build-arg VERSION="$version" servego
  docker compose up -d --no-build --wait servego
  docker compose exec -T servego servego version
)
```

确认输出包含 `v0.1.0-rc.2`，登录后核对资产、账单和续费日期。

</details>

<details>
<summary>查看状态、重新启动或补发初始化码</summary>

上面的命令结束后会回到原目录。先运行 `cd servego`，再按需选择命令。

| 操作 | 命令 |
| --- | --- |
| 查看状态与日志 | `docker compose ps`、`docker compose logs --tail=50 servego` |
| 暂停服务 | `docker compose stop servego` |
| 启动已有实例 | `docker compose up -d --no-build --wait servego` |
| 建号前补发初始化码，旧码立即失效 | `docker compose run --rm --no-deps servego setup-token` |

启动失败或浏览器提示来源不受信任时，检查 `.env` 的 `SERVEGO_ORIGIN` 是否与浏览器地址的协议、主机和端口完全一致。默认时区为 `Asia/Singapore`。需要调整时在 `.env` 设置 `SERVEGO_TIMEZONE`，再运行上表的启动命令。更多配置见[部署与维护](docs/deployment.md)。

</details>

## 日常使用

- **服务器资产**　手填、从 CSV 导入，或粘贴控制台文字在浏览器内识别。可按服务商、用途、IP 和标签查找机器。
- **费用与账单**　支持九种币种，按原币汇总月均预算、预计年费和实付金额。可记录月付、季付、半年付、年付、按量月预算和免费资产。
- **续费提醒**　付款和到期同日时合并提醒，日期不同则分别显示。可导出日历或启用 HTTPS Webhook。自动续费仍需手动核实扣款。
- **系统设置**　配置外部提醒、下载加密备份、修改密码和查看操作记录。读取密码或 SSH 私钥等敏感操作需要重新验密。

ServeGo 不执行远程命令，也不会替你向服务商付款。

<a name="inventory-preview"></a>

<details>
<summary>开发版 · 找到一台服务器并核对续费</summary>

从 `main` 分支[启动本机试用](#source)，在「服务器资产」里试试以下操作。

1. 按 <kbd>/</kbd> 聚焦搜索，输入 `东京 Northstar`。空格分隔的关键词需要全部匹配，顺序不限。只剩一台时按 <kbd>Enter</kbd> 查看详情。按 <kbd>Esc</kbd> 关闭详情，回到搜索框后再按一次清空搜索。
2. 搜索 `2001:db8::10`，点列表中的地址即可复制这条 IPv6。点旁边的 `+1` 可以查看同一台机器的其他地址。
3. 选「近期」查看已逾期及未来 30 天内的付款或到期事项。同一台机器只计一次。还可按服务商、地区和付款周期缩小范围。预算按所有匹配页中的在用资产分币种汇总，CSV 包含所有匹配页。
4. 在列表直接点「登记付款」，或先打开详情对照两个日期。示例中 `edge-tokyo` 应在 12 月 29 日付款，服务到次年 1 月 2 日才结束。

![服务器详情并排显示下次付款日和实际到期日，下方列出两个地址、硬件配置和付款记录](docs/images/server-detail.png)

编辑服务器时可预览月均费用和预计年费。两种日期相同时，可用「到期日同付款日」填入一次，之后仍可分别修改。关闭有改动的资产或付款表单时，可以选择继续编辑。

</details>

<details>
<summary>在续费月历上核对计划和实付</summary>

打开「续费提醒 → 续费月历」，选择月份，点选有标记的日期查看当天事项。再次点选或选择「查看全月」可返回整月列表。

![12 月续费月历，4 日和 18 日有实付记录，29 日和 31 日有付款安排](docs/images/renewal-planner.png)

示例中，12 月还有 198 元和 6.50 美元的固定付款安排。4 日和 18 日已经付过的钱按实际付款日单独汇总。点「查看付款明细」可核对当月每笔账，导出 `.ics` 时只包含提醒。

<img src="docs/images/payment-review.png" width="460" alt="登记付款时对照服务商、上次实付，以及顺延前后的付款日和到期日" />

登记付款时先核对服务商和上次实付。「顺延一个账期」会分别预览新的付款日和到期日，保存前可以恢复原日期。同一台机器当天已有同币种、同金额的记录时，需要确认这是另一笔付款。

</details>

<details>
<summary>查看续费核对、导入预览和手机界面</summary>

![续费提醒中并排显示上次实付、付款日与服务到期日](docs/images/renewals.png)

![导入预览中检查三台服务器的币种和日期](docs/images/transfer.png)

<img src="docs/images/mobile.png" alt="开发版手机资产清单，可直接复制地址和登记付款" width="320" />

</details>

<a name="guides"></a>

## 使用文档

[部署与恢复](docs/deployment.md) · [CSV 字段与日历](docs/transfer.md) · [安全说明](SECURITY.md) · [从源码运行](#source)

<details>
<summary>单文件部署与本机开发</summary>

用非特权账号在专用目录中运行。先将私网 HTTPS 地址换成自己的实际地址，按上文配置反向代理。Windows PowerShell 请将 `./servego` 换成 `.\servego.exe`。

```sh
./servego init
./servego serve --origin https://vps.example.net
```

通过 HTTPS 入口打开应用，用 `init` 输出的一次性码完成建号。仅限本机开发时，可将第二行替换为 `./servego serve --dev-http --origin http://127.0.0.1:18880`。这个模式会保留数据。

</details>

<details>
<summary>从表格迁入资产</summary>

使用 UTF-8、逗号分隔的 CSV，支持中英文表头。每批最多 100 台、512 KiB。仅名称必填，提供金额时还需注明币种和账期。

```csv
name,provider,region,ips,currency,amount,period,due_on,expires_on,auto_renew
edge-01,Example,Tokyo,192.0.2.10;2001:db8::10,JPY,880,monthly,2028-02-28,2028-02-29,true
```

浏览器会拒绝未识别的列，仅将模板字段提交给你的实例。服务商和名称都相同的记录会阻止整批导入，归档资产也参与判重。导出覆盖所有匹配页，不含 SSH 用户名、地址标签、备注、凭据和付款历史。[查看完整字段与日历规则](docs/transfer.md)。

</details>

<details>
<summary>加密备份与离线恢复</summary>

在「系统设置 → 数据备份」下载 `.sgb`。也可以在单文件部署的工作目录使用以下命令。恢复前先停止原服务，使用全新目录，准备备份密码和原始密钥。

```sh
./servego backup --backup .local/snapshot.sgb
./servego restore --backup .local/snapshot.sgb --data-dir .local/restored --key-file .local/secrets/master.key
```

数据库内的名称、地址和普通备注可直接读取，请勿在这些字段中填写秘密信息。CSV 和日历均为明文，不能作为整库备份。[查看恢复、升级与密钥轮换步骤](docs/deployment.md)。

</details>

<a name="source"></a>

<details>
<summary>从源码运行</summary>

使用 Go 1.26.12 或兼容的新版本、Node.js 22.12+ 和 npm。在源码根目录先构建前端，再启动试用。

```sh
npm ci --prefix web
npm run build --prefix web
go run ./cmd/servego demo
```

需要独立程序时运行 `go build ./cmd/servego`。

</details>

## 参与项目

[贡献指南](CONTRIBUTING.md) · [报告问题或建议](https://github.com/vaizhong/ServeGo/issues/new/choose) · [更新记录](CHANGELOG.md) · [发行手册](docs/releasing.md) · [产品调研](docs/product.md)

公开讨论和截图请使用虚构数据。发现安全问题时请[私密报告](https://github.com/vaizhong/ServeGo/security/advisories/new)。[安全边界](SECURITY.md)与[历史部署验证](docs/security-validation.md)说明了适用范围和已做的检查。

采用 [MIT 许可证](LICENSE)。第三方依赖遵循各自的[许可声明](THIRD_PARTY_NOTICES.txt)。
