<p align="center">
  <img src="web/public/servego.svg" width="68" height="68" alt="ServeGo" />
</p>

<h1 align="center">ServeGo</h1>

<p align="center"><strong>A self-hosted VPS inventory and renewal ledger</strong></p>

<p align="center">
  <a href="https://github.com/vaizhong/ServeGo/releases"><img alt="Releases, including pre-releases" src="https://img.shields.io/github/v/release/vaizhong/ServeGo?include_prereleases&amp;label=release&amp;color=0B625C&amp;logo=github" /></a>
  <a href="https://github.com/vaizhong/ServeGo/actions/workflows/checks.yml"><img alt="Checks on main" src="https://github.com/vaizhong/ServeGo/actions/workflows/checks.yml/badge.svg?branch=main" /></a>
  <a href="https://github.com/vaizhong/ServeGo/blob/main/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/vaizhong/ServeGo?logo=go&amp;logoColor=white&amp;color=007D9C" /></a>
  <a href="#docker"><img alt="Docker Compose" src="https://img.shields.io/badge/Docker-Compose-2563EB?logo=docker&amp;logoColor=white" /></a>
  <a href="LICENSE"><img alt="MIT license" src="https://img.shields.io/github/license/vaizhong/ServeGo?color=0B625C" /></a>
</p>

<p align="center">
  <a href="README.md">简体中文</a> · <strong>English</strong><br />
  <a href="#download">Downloads</a> ·
  <a href="#demo">Demo</a> ·
  <a href="#docker">Docker</a> ·
  <a href="#guides">Docs</a>
</p>

A payment can be due on the 28th even when service runs through the 1st of next month. Check both dates and your last payment across providers in one place.

One Go executable includes the Vue 3 interface and stores data locally in SQLite. No agents or provider API keys are required. The UI and CLI messages are in **Simplified Chinese**.

<picture>
  <source media="(max-width: 520px)" srcset="docs/images/mobile.png" />
  <img src="docs/images/inventory.png" alt="ServeGo inventory with monthly costs, payment or expiry dates and a payment button for each paid VPS" />
</picture>

This preview shows the `main` branch. [Explore the new inventory](#inventory-preview) · [Build from source](#source). The downloads and one-command deployment below still use `v0.1.0-rc.2`.

<a name="download"></a>

## Downloads

[v0.1.0-rc.2 · Pre-release](https://github.com/vaizhong/ServeGo/releases/tag/v0.1.0-rc.2) · [Source + Docker Compose](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/servego_0.1.0-rc.2_source.zip) · [SHA256SUMS](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/SHA256SUMS) · [All releases](https://github.com/vaizhong/ServeGo/releases)

| Platform | x64 | ARM64 |
| --- | --- | --- |
| Windows | [Windows x64 · ZIP](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/servego_0.1.0-rc.2_windows_amd64.zip) | — |
| Linux | [Linux x64 · tar.gz](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/servego_0.1.0-rc.2_linux_amd64.tar.gz) | [Linux ARM64 · tar.gz](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/servego_0.1.0-rc.2_linux_arm64.tar.gz) |
| macOS | [Intel Mac · tar.gz](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/servego_0.1.0-rc.2_darwin_amd64.tar.gz) | [Apple Silicon · tar.gz](https://github.com/vaizhong/ServeGo/releases/download/v0.1.0-rc.2/servego_0.1.0-rc.2_darwin_arm64.tar.gz) |

Each archive includes the executable, a sample CSV and documentation. [Check the SHA-256 digest](docs/releasing.md) before extracting. The binaries are unsigned. The macOS builds have not been notarized or tested on a Mac.

**Upgrading from RC1?** [Back up your data and verify the original key](docs/deployment.md#升级与回退). For a binary installation, stop the service, replace the executable and restart with the same working directory and flags. For Docker, follow the [upgrade steps](#docker-upgrade). RC2 adds no database migrations. Skip `init` on existing instances.

<a name="demo"></a>

## Try the demo

Extract the archive and open a terminal in that directory. Run `.\servego.exe demo` in Windows PowerShell or `./servego demo` on Linux and macOS.

Open <http://127.0.0.1:18881> and sign in as `demo` with the temporary password printed in the terminal. If the port is busy, append `--port 18882` and use that port in the URL.

1. Under **续费提醒** (renewals), find `edge-tokyo`. Check the last payment, next payment date and service expiry. Select **登记付款 → 顺延一个账期** to advance one period, review both dates and save.
2. Under **服务器资产 → 导入 / 导出** (inventory → import / export), select the bundled [examples/servers.csv](examples/servers.csv). Preview the three servers, confirm, then try again to see duplicate detection.
3. Open **续费提醒 → 续费月历** (renewals → calendar) and select **查看付款明细** (view payments) to find the payment you just recorded. The calendar totals scheduled and actual payments separately by currency. The `.ics` export includes only reminders.

**The demo runs in memory.** Press `Ctrl+C` to discard all seven sample servers, five sample payments and your changes. The demo never reads your persistent database. Credential storage, external notification settings, backup export and password changes are disabled. Use fictional data. Downloads remain on your device.

<a name="docker"></a>

## Deploy with Docker in one step

**For a new installation**, the block below builds a local image from `v0.1.0-rc.2` and starts a persistent, single-admin instance. The host needs Git, Bash and Docker Compose with `docker compose up --wait` support. Docker handles Go and Node.js.

1. Configure a trusted, private HTTPS reverse proxy on the host to forward requests to `http://127.0.0.1:18880`. To explore locally without a proxy, [try the demo](#demo).
2. In a writable directory with no existing `servego` subdirectory, **paste the entire block into Bash**. At `HTTPS URL >` enter the address you will open in the browser, such as `https://vps.example.net`. Include any nonstandard port. Omit paths and the trailing slash.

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

3. Once the health check passes, open the printed `URL`. Enter the one-time `Setup code` to create the sole administrator. Keep this code private. Port `18880` is for the local reverse proxy only.

> [!IMPORTANT]
> **Do not repeat the first-install block on an existing instance.** The database lives under `servego/data/` and the original vault key at `servego/secrets/master.key`. Store the encrypted backup, backup password and key separately. The backup excludes the key.

<a name="docker-upgrade"></a>

<details>
<summary>Upgrade an existing Docker instance from RC1</summary>

If you originally cloned the repository as shown above, complete your backup and run this block in the existing `servego` checkout. Keep your `.env`, data directory and keys in place. The service restarts once the new image is built.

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

Check that the output includes `v0.1.0-rc.2`. Sign in and verify your inventory, payments and renewal dates.

</details>

<details>
<summary>Check status, restart or replace the setup code</summary>

The block returns you to your starting directory. Run `cd servego` once, then choose the command you need.

| Task | Command |
| --- | --- |
| Check status and logs | `docker compose ps` and `docker compose logs --tail=50 servego` |
| Stop the service | `docker compose stop servego` |
| Start an existing instance | `docker compose up -d --no-build --wait servego` |
| Replace the code before registration, invalidating the old one | `docker compose run --rm --no-deps servego setup-token` |

If startup fails or the browser reports an untrusted origin, check that `SERVEGO_ORIGIN` in `.env` exactly matches the scheme, host and port in the address bar. The default time zone is `Asia/Singapore`. To change it, set `SERVEGO_TIMEZONE` in `.env` and run the start command above. See the [operations guide](docs/deployment.md) for more options.

</details>

## Everyday use

- **Inventory (服务器资产)** lets you enter a server, paste console text for in-browser parsing or import CSV. Search by provider, purpose, IP or tag.
- **Billing (费用与账单)** groups monthly budgets, projected annual costs and actual payments by currency. It supports nine currencies and monthly, quarterly, half-yearly, yearly, usage-based and free plans.
- **Renewals (续费提醒)** shows one reminder when payment and expiry coincide, or two when they differ. Export a calendar snapshot or enable HTTPS webhooks. Verify auto-renewal charges manually.
- **Settings (系统设置)** lets you configure notifications, download encrypted backups, change your password and review the audit log. Revealing a password or SSH key requires recent reauthentication.

ServeGo never executes remote commands or pays providers on your behalf.

<a name="inventory-preview"></a>

<details>
<summary>Development preview · Find a server and check its renewal</summary>

[Run the demo from source](#source) on `main` and open **Inventory (服务器资产)**.

1. Press <kbd>/</kbd> to focus search and enter `东京 Northstar`. All space-separated terms must match, in any order. Press <kbd>Enter</kbd> to open the only result. Press <kbd>Esc</kbd> to close the details, then press it again in the search box to clear the query.
2. Search for `2001:db8::10` and click the address to copy that IPv6 address. Select `+1` to see the other addresses on the same server.
3. Choose **Upcoming (近期)** for overdue items and payments or expiries in the next 30 days. Each server counts once. Refine the list by provider, region or billing cycle. Budgets include active servers across all matching pages, grouped by currency. The CSV contains all matching pages.
4. Select **Record payment (登记付款)** in the list or open the details to compare dates first. In this example, payment for `edge-tokyo` is due on December 29 and service expires on January 2.

![Server details with the payment and service expiry dates side by side, two addresses, hardware and payment history](docs/images/server-detail.png)

The editor previews monthly and projected annual costs. If both dates coincide, **Copy payment date (到期日同付款日)** fills in the expiry date once. You can still edit either date independently. If you close an edited server or payment form, you can choose to keep editing.

</details>

<details>
<summary>Compare scheduled and recorded payments on the renewal calendar</summary>

Open **Renewals → Calendar (续费提醒 → 续费月历)**, choose a month and select a marked date to see that day's entries. Select the date again or choose **View full month (查看全月)** to return to the monthly list.

![December calendar with payments recorded on the 4th and 18th and scheduled for the 29th and 31st](docs/images/renewal-planner.png)

In this example, December has two scheduled charges of CNY 198 and USD 6.50. Payments made on the 4th and 18th appear in a separate total by payment date and currency. Select **View payments (查看付款明细)** to check each entry for the month. The `.ics` export includes only reminders.

<img src="docs/images/payment-review.png" width="460" alt="Payment form with the provider, last payment and both dates before and after advancing one cycle" />

Check the provider and the last payment before saving. **Advance one cycle (顺延一个账期)** previews the next payment and expiry dates separately. You can restore both dates before saving. If the same server already has a payment for that date, amount and currency, ServeGo asks you to confirm the additional charge.

</details>

<details>
<summary>View renewals, import preview and mobile inventory</summary>

![Renewal tasks showing previous payments, payment deadlines and service expiries](docs/images/renewals.png)

![Import preview for three servers showing currencies and dates](docs/images/transfer.png)

<img src="docs/images/mobile.png" alt="Mobile development preview with actions to copy an address and record a payment" width="320" />

</details>

<a name="guides"></a>

## Documentation

[Deployment and recovery](docs/deployment.md) · [CSV and calendars](docs/transfer.md) · [Security](SECURITY.md) · [Build from source](#source). The detailed guides are in Chinese.

<details>
<summary>Run the binary with persistent storage</summary>

Use an unprivileged account in a dedicated directory. Replace the example URL with your private HTTPS origin and configure the reverse proxy as above. In Windows PowerShell, use `.\servego.exe` in place of `./servego`.

```sh
./servego init
./servego serve --origin https://vps.example.net
```

Open the HTTPS address and create the administrator with the one-time code from `init`. For loopback-only development, the second command can be replaced with `./servego serve --dev-http --origin http://127.0.0.1:18880`. This mode persists data.

</details>

<details>
<summary>Import a spreadsheet</summary>

Use a UTF-8, comma-separated CSV with Chinese or English headers. Each batch can contain up to 100 servers and 512 KiB. Only `name` is required. When you provide an amount, include the currency and billing period.

```csv
name,provider,region,ips,currency,amount,period,due_on,expires_on,auto_renew
edge-01,Example,Tokyo,192.0.2.10;2001:db8::10,JPY,880,monthly,2028-02-28,2028-02-29,true
```

The browser rejects unknown columns and submits only supported fields to your instance. A matching provider and name, including archived records, blocks the whole batch. Export covers every matching page and omits SSH usernames, address labels, notes, credentials and payment history. See the [CSV and calendar reference](docs/transfer.md).

</details>

<details>
<summary>Back up and restore offline</summary>

Download an encrypted `.sgb` file under **系统设置 → 数据备份**, or run the following commands in the working directory of a binary installation. Before restoring, stop the service, prepare a fresh directory and have the backup password and original key ready.

```sh
./servego backup --backup .local/snapshot.sgb
./servego restore --backup .local/snapshot.sgb --data-dir .local/restored --key-file .local/secrets/master.key
```

Keep secrets out of names, addresses and notes. These fields are readable in the database. CSV and calendar exports are plain text and cannot restore a full instance. See the [restore, upgrade and key rotation guide](docs/deployment.md).

</details>

<a name="source"></a>

<details>
<summary>Build from source</summary>

Install Go 1.26.12 or a compatible newer version, Node.js 22.12+ and npm. From the source root, build the frontend before starting the demo.

```sh
npm ci --prefix web
npm run build --prefix web
go run ./cmd/servego demo
```

Run `go build ./cmd/servego` for a standalone executable.

</details>

## Contributing

[Contribution guide](CONTRIBUTING.md) · [Report a bug or request a feature](https://github.com/vaizhong/ServeGo/issues/new/choose) · [Changelog](CHANGELOG.md) · [Release process](docs/releasing.md) · [Product research](docs/product.md)

Use fictional data in reports and screenshots. [Report vulnerabilities privately](https://github.com/vaizhong/ServeGo/security/advisories/new). See the [security policy](SECURITY.md) and [past deployment checks](docs/security-validation.md) for scope and limitations.

Released under the [MIT license](LICENSE). Third-party components retain their [respective licenses](THIRD_PARTY_NOTICES.txt).
