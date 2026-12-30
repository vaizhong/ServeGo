<p align="center"><img src="web/public/servego.svg" width="64" alt="ServeGo" /></p>

# ServeGo

[简体中文](README.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT](LICENSE)

ServeGo is a self-hosted inventory and renewal ledger for people who run VPSs across several providers. It keeps the next payment date, actual service expiry and last recorded payment separate. You can check a provider invoice against the ledger before moving either date.

The Go executable includes the Vue 3 interface and uses SQLite on local disk. It needs no agent on your servers, cloud account or provider API token. The interface and CLI messages are currently in **Simplified Chinese**. There is one administrator per instance.

![Inventory, upcoming dates and costs by original currency](docs/images/inventory.png)

## Try it locally

From a binary archive, run `./servego demo` or `.\servego.exe demo` in Windows PowerShell. To build from source, use Go 1.26.12 or a compatible newer release, Node.js 22.12+ and npm.

```sh
npm ci --prefix web
npm run build --prefix web
go run ./cmd/servego demo
```

Open <http://127.0.0.1:18881> and sign in as `demo` with the temporary password printed in the terminal. Add `--port 18882` to select a different port. Seven fictional servers and five sample payments are stored in memory. Stop the process to discard changes. Local downloads remain on disk. The demo disables credential storage, password changes, backup export and outbound notification settings.

| Interface label | What to try |
| --- | --- |
| 服务器资产 | Search and sort inventory. Choose 导入 / 导出 to preview the [sample CSV](examples/servers.csv). Check the three rows, then confirm. Repeating the import shows duplicates. |
| 费用与账单 | Compare planned costs with recorded payments in the original currencies. Filter the ledger by year, currency or server. |
| 续费提醒 | Compare payment and expiry dates. 登记付款 records a payment. 顺延一个账期 moves existing dates by one billing period. 导出日历 downloads an all-day ICS snapshot. |
| 系统设置 | Configure a public HTTPS webhook, export an encrypted backup, change the administrator password or review audit entries. Sensitive changes require recent reauthentication on a persistent instance. |

## Move a spreadsheet

CSV files use UTF-8, comma separators and a header. Only `name` is required. Include both an ISO currency code and a period when providing an amount. Use the total price per period in major units and dates in `YYYY-MM-DD`. For example:

```csv
name,provider,region,ips,currency,amount,period,due_on,expires_on,auto_renew
edge-01,Example,Tokyo,192.0.2.10;2001:db8::10,JPY,880,monthly,2028-02-28,2028-02-29,true
```

The browser parses the file and sends only supported fields to your own instance. Unknown columns are rejected. A batch may contain up to 100 assets and 512 KiB. A matching provider and name, including archived records, blocks the entire import. No existing records are updated. See the [column reference](docs/transfer.md).

CSV exports cover all filtered pages and include addresses, configuration, tags and billing fields in plain text. They omit SSH usernames, address labels, notes, credentials and payment history. ICS files are one-time snapshots. Neither format is a full backup.

## Set up a persistent instance

Keep the service on a private network behind a trusted HTTPS reverse proxy. The application has access to the vault key at runtime. Ordinary inventory fields and notes are readable in the database. Keep all secrets out of these fields.

**Binary installation** uses a dedicated working directory and an unprivileged account. Replace the example origin with the browser-facing HTTPS origin, without a trailing slash. Forward it to `127.0.0.1:18880`.

```sh
./servego init
./servego serve --origin https://servego.example.net
```

**Docker Compose** requires a full source checkout. Copy `.env.example` to `.env`, set `SERVEGO_ORIGIN` and adjust `SERVEGO_TIMEZONE` if needed. The default is `Asia/Singapore`.

```sh
docker compose --profile setup run --build --rm init
docker compose up -d --no-build servego
docker compose ps
```

Use the one-time code printed by `init` to create your administrator in the browser. Run `setup-token` locally for a replacement before account creation. Do not run `init` again during upgrades. For local-only HTTP development, the binary accepts `serve --dev-http --origin http://127.0.0.1:18880` on loopback.

**Back up the vault key separately.** The defaults are `.local/secrets/master.key` for a binary and `secrets/master.key` for Compose. Encrypted `.sgb` snapshots do not include the key. A restore requires the original key and a separate backup password. Stop the service and restore into a new directory without overwriting the original database.

```sh
./servego backup --backup .local/snapshot.sgb
./servego restore --backup .local/snapshot.sgb --data-dir .local/restored --key-file .local/secrets/master.key
```

See the [operations guide](docs/deployment.md) for upgrade, rollback, notification and key rotation instructions. ServeGo never executes remote commands or pays invoices. Marking a plan as auto-renewing does not record a payment.

## Development

[Product research](docs/product.md) · [Contributing](CONTRIBUTING.md) · [Release process](docs/releasing.md) · [Changelog](CHANGELOG.md) · [Third-party notices](THIRD_PARTY_NOTICES.txt)

Use synthetic data in reports. Follow [SECURITY.md](SECURITY.md) for private disclosures.
