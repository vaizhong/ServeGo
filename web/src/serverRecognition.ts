import type { Address, Billing, ServerInput } from "./models";
import { currencies, parseAmount } from "./format.ts";

type AssetFields = Pick<
  ServerInput,
  | "name"
  | "provider"
  | "region"
  | "os"
  | "cpu"
  | "memory_mb"
  | "disk_gb"
  | "ssh_host"
  | "ssh_port"
  | "ssh_user"
  | "addresses"
>;

export interface RecognizedServer {
  fields: Partial<AssetFields>;
  billing: Partial<Billing>;
  extras: { label: string; value: string }[];
  notices: string[];
  containsCredentials: boolean;
}

const labels = {
  name: "服务器名称|实例名称|主机名称|Server name|Instance name|Hostname",
  provider: "服务商|供应商|Provider",
  region: "地区|地域|区域|Region|Location",
  spec: "实例规格|套餐规格|配置规格|Specifications|Plan",
  cpu: "CPU(?:核数)?|vCPU|处理器",
  memory: "内存(?:大小)?|RAM|Memory",
  disk: "SSD系统盘|系统盘|硬盘|磁盘|Disk|Storage",
  os: "操作系统|系统镜像|Operating system|OS",
  publicIP:
    "公网\\s*IP(?:v[46])?|Public\\s*IP(?:v[46])?|Public IPv[46] address",
  ip: "IP(?:v[46])?(?:\\s*地址)?|IPv[46] address|私网\\s*IP(?:v[46])?|Private\\s*IP(?:v[46])?",
  host: "SSH主机|SSH host|主机地址",
  user: "登录信息|登录用户|用户名|SSH用户(?:名)?|SSH user|Username|Login(?: information)?",
  port: "SSH端口|SSH port",
  expiry:
    "到期时间|到期日期|实际到期日|Expiration(?: date)?|Expires(?: on)?|Expiry(?: date)?",
  price:
    "服务器价格|续费价格|续费金额|套餐价格|每账期金额|价格|Price|Renewal price",
  currency: "币种|结算货币|Currency",
  period: "付款周期|付费周期|计费周期|账期|Billing cycle|Billing period",
  method: "付费方式|计费方式|Payment method|Billing type",
  due: "下次付款日|下次付款时间|下次续费时间|Next payment(?: date)?|Next due(?: date)?|Renewal date",
  autoRenew: "自动续费(?:状态)?|Auto renew(?:al)?",
  bandwidth: "公网带宽|网络带宽|带宽|Bandwidth",
  traffic: "套餐流量|流量套餐|Traffic allowance|Transfer allowance",
  reset: "重置流量|流量重置时间|流量重置日期|Traffic reset(?: date)?",
  created: "服务商创建时间|创建时间|创建日期|Created(?: at| on)?",
};
const fieldHeading = new RegExp(
  `^(?:${Object.values(labels).join("|")})(?:\\s*[:：]\\s*|\\s+|$)`,
  "i",
);
const sectionHeading =
  /^(?:配置信息|访问控制|网络|费用信息|计费信息|登录信息|连接信息|DNS|监控|仪表盘|AI辅助)$/i;
const loginHeading = new RegExp(
  `^(${labels.user})(?:\\s*[:：]\\s*|\\s+|$)(.*)$`,
  "i",
);
const secretHeading =
  /^(?:登录密码|初始密码|root密码|SSH密码|密码|password|SSH password|私钥|private key)(?:\s*[:：]\s*|\s+|$)(.*)$/i;

function assetLines(text: string): string[] {
  const lines = text
    .replace(/<[^>]*>/g, " ")
    .replace(/[*`]/g, "")
    .split(/\r?\n/)
    .map((line) => line.trim().replace(/\s+svg$/i, ""))
    .filter((line) => line && !/^svg$/i.test(line));
  const safe: string[] = [];
  for (let i = 0; i < lines.length; i++) {
    if (/-----BEGIN .*PRIVATE KEY-----/.test(lines[i])) {
      while (i < lines.length && !/-----END .*PRIVATE KEY-----/.test(lines[i]))
        i++;
      continue;
    }
    const secret = lines[i].match(secretHeading);
    if (secret) {
      if (!secret[1] && lines[i + 1] && !fieldHeading.test(lines[i + 1])) i++;
      continue;
    }
    const login = lines[i].match(loginHeading);
    if (login) {
      const value = login[2] || lines[i + 1] || "";
      const user = value.match(/^[a-zA-Z_][a-zA-Z0-9_.-]{0,63}(?=\s|$)/)?.[0];
      if (user) {
        safe.push(`${login[1]}: ${user}`);
        if (!login[2]) i++;
      }
      while (
        lines[i + 1] &&
        !fieldHeading.test(lines[i + 1]) &&
        !sectionHeading.test(lines[i + 1])
      )
        i++;
      continue;
    }
    safe.push(lines[i]);
  }
  return safe;
}

export function editableAssetText(text: string): string {
  return assetLines(text).join("\n");
}

function readValues(lines: string[], label: string): string[] {
  const pattern = new RegExp(`^(?:${label})(?:\\s*[:：]\\s*|\\s+|$)(.*)$`, "i");
  const values: string[] = [];
  for (let i = 0; i < lines.length; i++) {
    const match = lines[i].match(pattern);
    if (!match) continue;
    const value = match[1].trim() || lines[i + 1];
    if (value && !fieldHeading.test(value) && !sectionHeading.test(value))
      values.push(value);
  }
  return [...new Set(values)];
}

function addressesIn(value: string): string[] {
  const result: string[] = [];
  for (const match of value.matchAll(
    /(?<![\da-f:.])(?:\d{1,3}(?:\.\d{1,3}){3}|[a-f\d]*:[a-f\d:.]+)(?![\da-f:.])/gi,
  )) {
    const address = match[0];
    if (address.includes(":")) {
      try {
        result.push(new URL(`http://[${address}]/`).hostname.slice(1, -1));
      } catch {
        /* Dates, times and malformed IPv6 are not addresses. */
      }
    } else if (
      address
        .split(".")
        .every(
          (part) => /^(?:0|[1-9]\d{0,2})$/.test(part) && Number(part) <= 255,
        )
    ) {
      result.push(address);
    }
  }
  return [...new Set(result)];
}

function capacities(value: string): number[] {
  return [
    ...value.matchAll(
      /(\d+(?:\.\d+)?)\s*(TiB|TB|GiB|GB|MiB|MB|G|M)(?![a-z])/gi,
    ),
  ].map(
    (match) =>
      Number(match[1]) *
      (/^T/i.test(match[2]) ? 1024 ** 2 : /^G/i.test(match[2]) ? 1024 : 1),
  );
}

function calendarDate(value: string): string | undefined {
  const match = value.match(
    /\b(20\d{2}|21\d{2}|2200)[-/年](\d{1,2})[-/月](\d{1,2})(?:日|\b)/,
  );
  if (!match) return;
  const [year, month, day] = match.slice(1).map(Number);
  const date = new Date(Date.UTC(year, month - 1, day));
  if (
    date.getUTCFullYear() !== year ||
    date.getUTCMonth() !== month - 1 ||
    date.getUTCDate() !== day
  )
    return;
  return `${year}-${String(month).padStart(2, "0")}-${String(day).padStart(2, "0")}`;
}

function calendarTimestamp(value: string): string | undefined {
  const date = calendarDate(value);
  if (!date) return;
  const time = value.match(/\b([01]\d|2[0-3]):([0-5]\d)(?::([0-5]\d))?\b/);
  return time
    ? `${date} ${time[1]}:${time[2]}${time[3] ? ":" + time[3] : ""}`
    : date;
}

function billingPeriod(value: string): string | undefined {
  const found = [
    [/半年付|半年|6\s*(?:个月|months?)|\bsemiannual\b/i, "semiannual"],
    [/季付|季度|3\s*(?:个月|months?)|\bquarterly\b/i, "quarterly"],
    [
      /(?<!半)年付|按年|每年|^包年(?:$|[（(\s])|\b(?:yearly|annual|annually)\b|[\/／]\s*(?:年|year\b|yr\b)/i,
      "yearly",
    ],
    [
      /月付|按月|每月|^包月(?:$|[（(\s])|\bmonthly\b|[\/／]\s*(?:月|month\b|mo\b)/i,
      "monthly",
    ],
    [/免费|\bfree\b/i, "free"],
  ] as const;
  const matches = found.filter(([pattern]) => pattern.test(value));
  return matches.length === 1 ? matches[0][1] : undefined;
}

function priceCurrency(value: string): string | undefined {
  const code = value
    .match(/(?<![a-z])(CNY|USD|EUR|GBP|JPY|HKD|SGD|AUD|CAD)(?![a-z])/i)?.[1]
    .toUpperCase();
  if (code) return code;
  for (const [pattern, currency] of [
    [/HK\$|港币|港元/i, "HKD"],
    [/SG\$|新加坡元/i, "SGD"],
    [/AU\$|澳元/i, "AUD"],
    [/CA\$|加元/i, "CAD"],
    [/US\$|美元/i, "USD"],
    [/日元/i, "JPY"],
    [/欧元|€/i, "EUR"],
    [/英镑|£/i, "GBP"],
    [/人民币|RMB|[¥￥]/i, "CNY"],
  ] as const)
    if (pattern.test(value)) return currency;
}

function providerFromLinks(lines: string[]): string | undefined {
  for (const match of lines.join("\n").matchAll(/https?:\/\/[^\s)<>]+/gi)) {
    try {
      const host = new URL(match[0]).hostname.toLowerCase();
      if (host === "akile.ai" || host === "www.akile.ai") return "Akile";
    } catch {
      /* A malformed pasted link is not a provider identity. */
    }
  }
}

// Only labeled asset data enters the result; credentials and monitoring readings are excluded.
export function recognizeServer(text: string): RecognizedServer {
  const lines = assetLines(text);
  const read = (label: string) => readValues(lines, label)[0] || "";
  const names = readValues(lines, labels.name);
  if (names.length > 1)
    throw new Error("检测到多个服务器名称，请一次粘贴一台服务器的信息。");
  const fields: Partial<AssetFields> = {};
  if (names[0]) fields.name = names[0];
  for (const key of ["provider", "region"] as const) {
    const value = read(labels[key]);
    if (value) fields[key] = value;
  }
  if (!fields.provider) {
    const provider = providerFromLinks(lines);
    if (provider) fields.provider = provider;
  }
  const explicitOS = read(labels.os);
  const os = lines
    .join("\n")
    .match(
      /\b(Rocky\s*Linux|AlmaLinux|Ubuntu|Debian|CentOS|Fedora|Windows(?: Server)?)(?:[ /_-]+(\d+(?:\.\d+)?))?/i,
    );
  if (explicitOS) fields.os = explicitOS;
  else if (os)
    fields.os = `${os[1].replace(/Rocky\s*Linux/i, "Rocky Linux")}${os[2] ? " " + os[2] : ""}`;

  const spec = read(labels.spec);
  const cpu = read(labels.cpu);
  const cores =
    spec.match(/(\d+)\s*(?:核|vCPU|cores?)/i)?.[1] ||
    cpu.match(/^(\d+)(?:\s*(?:核|vCPU|cores?))?$/i)?.[1];
  if (cores && Number(cores) > 0) fields.cpu = Number(cores);
  const sizes = capacities(spec);
  const memory = capacities(read(labels.memory))[0] ?? sizes[0];
  const disk = capacities(read(labels.disk))[0] ?? sizes[1];
  if (memory && Number.isInteger(memory)) fields.memory_mb = memory;
  if (disk && Number.isInteger(disk / 1024)) fields.disk_gb = disk / 1024;

  const publicIPs = readValues(lines, labels.publicIP).flatMap(addressesIn);
  const ips = [
    ...new Set([
      ...publicIPs,
      ...readValues(lines, labels.ip).flatMap(addressesIn),
    ]),
  ];
  const preferIPv4 = (values: string[]) =>
    values.find((ip) => !ip.includes(":")) || values[0];
  const host = read(labels.host) || preferIPv4(publicIPs) || preferIPv4(ips);
  if (host) fields.ssh_host = host;
  if (ips.length)
    fields.addresses = ips.map(
      (value) =>
        ({
          label: value.includes(":") ? "IPv6" : "IPv4",
          value,
        }) satisfies Address,
    );
  const login = read(labels.user);
  const user = login.match(/^[a-zA-Z_][a-zA-Z0-9_.-]{0,63}(?=\s|$)/)?.[0];
  if (user) fields.ssh_user = user;
  const port = read(labels.port);
  if (/^\d+$/.test(port) && Number(port) >= 1 && Number(port) <= 65535)
    fields.ssh_port = Number(port);

  const billing: Partial<Billing> = {};
  const extras: RecognizedServer["extras"] = [];
  const notices: string[] = [];
  const expiry = calendarDate(read(labels.expiry));
  const due = calendarDate(read(labels.due));
  if (expiry) billing.expires_on = expiry;
  if (due) billing.due_on = due;
  const price = read(labels.price);
  const method = read(labels.method);
  const period =
    billingPeriod(read(labels.period)) ||
    billingPeriod(method) ||
    billingPeriod(price);
  if (period) billing.period = period;
  else if (price || method) {
    billing.period = "";
    notices.push(
      "付款周期未明确，请选择月付、年付等账期；“包年包月”不是具体周期。",
    );
  }
  if (price) {
    const currency =
      priceCurrency(read(labels.currency)) || priceCurrency(price);
    const amounts = [
      ...price.split(/[\/／]/)[0].matchAll(/[+-]?\d+(?:,\d{3})*(?:\.\d+)?/g),
    ];
    if (currency && currency in currencies && amounts.length === 1) {
      try {
        billing.amount_minor = parseAmount(
          amounts[0][0].replaceAll(",", ""),
          currency,
        );
        billing.currency = currency;
      } catch {
        notices.push("价格格式或精度不明确，请手动确认金额。");
      }
    } else notices.push("检测到价格，但金额或币种未明确，请手动确认。");
    if (billing.amount_minor === undefined)
      extras.push({ label: "控制台价格", value: price });
  }
  if (period === "free") {
    if (billing.amount_minor !== undefined && billing.amount_minor > 0) {
      billing.period = "";
      notices.push("免费周期与价格不一致，请手动确认付款周期。");
    } else billing.amount_minor = 0;
  }
  if (method) extras.push({ label: "付费方式", value: method });
  const renewal = read(labels.autoRenew);
  if (/^(?:已开启|已启用|开启|启用|是|true|on|enabled)$/i.test(renewal))
    billing.auto_renew = true;
  else if (/^(?:已关闭|已禁用|关闭|禁用|否|false|off|disabled)$/i.test(renewal))
    billing.auto_renew = false;
  else if (lines.some((line) => /^(?:自动续费|Auto renew)/i.test(line)))
    notices.push("自动续费未给出开关状态，请手动确认。");
  const bandwidth = read(labels.bandwidth).match(
    /^(\d+(?:\.\d+)?)\s*(Kbps|Mbps|Gbps|Tbps)$/i,
  );
  if (bandwidth)
    extras.push({
      label: "公网带宽",
      value: `${bandwidth[1]} ${bandwidth[2]}`,
    });
  const traffic = read(labels.traffic).match(
    /^(\d+(?:\.\d+)?)\s*(TB|GB|MB|TiB|GiB|MiB)$/i,
  );
  if (traffic)
    extras.push({ label: "套餐流量", value: `${traffic[1]} ${traffic[2]}` });
  const reset = calendarTimestamp(read(labels.reset));
  const created = calendarTimestamp(read(labels.created));
  if (reset) extras.push({ label: "流量重置时间", value: reset });
  if (created) extras.push({ label: "服务商创建时间", value: created });
  return {
    fields,
    billing,
    extras,
    notices,
    containsCredentials: /密码|password|PRIVATE KEY|登录信息/i.test(text),
  };
}
