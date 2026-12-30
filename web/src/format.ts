import type { Server } from "./models";

export const currencies: Record<string, number> = {
  CNY: 2,
  USD: 2,
  EUR: 2,
  GBP: 2,
  JPY: 0,
  HKD: 2,
  SGD: 2,
  AUD: 2,
  CAD: 2,
};
export function providerRegion(server: Pick<Server, "provider" | "region">) {
  return [server.provider, server.region].filter(Boolean).join(" · ");
}
export const periods: Record<string, { label: string; months: number }> = {
  monthly: { label: "月付", months: 1 },
  quarterly: { label: "季付", months: 3 },
  semiannual: { label: "半年付", months: 6 },
  yearly: { label: "年付", months: 12 },
  usage: { label: "按量（月预算）", months: 1 },
  free: { label: "免费", months: 1 },
};
export function money(minor: number, currency: string): string {
  return new Intl.NumberFormat("zh-CN", {
    style: "currency",
    currency,
    currencyDisplay: "narrowSymbol",
    minimumFractionDigits: currencies[currency],
    maximumFractionDigits: currencies[currency],
  }).format(minor / 10 ** currencies[currency]);
}
export function amountText(minor: number, currency: string): string {
  return (minor / 10 ** currencies[currency]).toFixed(currencies[currency]);
}
export function parseAmount(value: string, currency: string): number {
  const digits = currencies[currency];
  if (
    !new RegExp(`^\\d+(?:\\.\\d{1,${digits || 1}})?$`).test(value) ||
    (digits === 0 && value.includes("."))
  )
    throw new Error("金额精度无效，请检查币种的小数位数");
  const [whole, fraction = ""] = value.split(".");
  const minor =
    Number(whole) * 10 ** digits + Number(fraction.padEnd(digits, "0"));
  if (!Number.isSafeInteger(minor) || minor > 1_000_000_000_000)
    throw new Error("金额超出允许范围");
  return minor;
}
export function today(timezone: string): string {
  const parts = new Intl.DateTimeFormat("en", {
    timeZone: timezone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts(new Date());
  return ["year", "month", "day"]
    .map((type) => parts.find((p) => p.type === type)!.value)
    .join("-");
}
export function timestamp(value: number, timezone: string, withYear = false): string {
  return new Intl.DateTimeFormat("zh-CN", {
    timeZone: timezone,
    ...(withYear ? { year: "numeric" as const } : {}),
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value * 1000));
}
export const eventNames: Record<string, string> = {
  payment: "付款",
  expiry: "到期",
  renewal: "续费",
  paid: "实付",
  test: "测试",
};
export function remaining(days: number): string {
  return days < 0 ? `已逾期 ${-days} 天` : days === 0 ? "今天" : `${days} 天后`;
}
export function advanceBillingDate(date: string, period: string): string {
  const [year, month, day] = date.split("-").map(Number);
  const lastDay = new Date(Date.UTC(year, month + periods[period].months, 0));
  return new Date(
    Date.UTC(
      lastDay.getUTCFullYear(),
      lastDay.getUTCMonth(),
      Math.min(day, lastDay.getUTCDate()),
    ),
  )
    .toISOString()
    .slice(0, 10);
}
export function sshCommand(host: string, port: number, user: string): string {
  return `ssh -p ${port} ${user ? user + "@" : ""}${host.includes(":") ? "[" + host + "]" : host}`;
}
