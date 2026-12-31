import type { ServerInput } from "./models";
import { periods } from "./format.ts";
import { annualBudget } from "./serverBilling.ts";

export function hasMissingPrice(server: ServerInput): boolean {
  return server.billing.period !== "free" && server.billing.amount_minor === 0;
}
export function monthlyCost(server: ServerInput): number | undefined {
  if (server.billing.period === "free") return 0;
  if (hasMissingPrice(server)) return;
  return server.billing.amount_minor / periods[server.billing.period].months;
}
export interface PortfolioCosts {
  active: number;
  free: number;
  missing: number;
  state: "empty" | "free" | "missing" | "known";
  budgets: { currency: string; monthly: number; annual: number }[];
}
export function portfolioCosts(servers: ServerInput[]): PortfolioCosts {
  const active = servers.filter((server) => server.status === "active");
  const totals = new Map<string, number>();
  let free = 0;
  let missing = 0;
  for (const server of active) {
    if (server.billing.period === "free") { free++; continue; }
    if (hasMissingPrice(server)) { missing++; continue; }
    const annual = annualBudget(server.billing.amount_minor, server.billing.period);
    totals.set(server.billing.currency, (totals.get(server.billing.currency) || 0) + annual);
  }
  const budgets = [...totals].sort(([a], [b]) => a.localeCompare(b))
    .map(([currency, annual]) => ({ currency, annual, monthly: Math.round(annual / 12) }));
  return {
    active: active.length, free, missing, budgets,
    state: !active.length ? "empty" : budgets.length ? "known" : missing ? "missing" : "free",
  };
}
export function regionalCosts(servers: ServerInput[], currency: string) {
  const totals = new Map<string, number>();
  for (const server of servers) {
    if (server.status !== "active" || server.billing.currency !== currency)
      continue;
    const monthly = monthlyCost(server);
    if (!monthly) continue;
    const region = server.region || "未填写地区";
    totals.set(region, (totals.get(region) || 0) + monthly);
  }
  const sorted = [...totals].sort((a, b) => b[1] - a[1]);
  const rows = sorted.slice(0, 5).map(([label, amount]) => ({ label, amount }));
  if (sorted.length > 5)
    rows.push({
      label: `其他地区（${sorted.length - 5}）`,
      amount: sorted.slice(5).reduce((sum, [, amount]) => sum + amount, 0),
    });
  const max = Math.max(...rows.map((row) => row.amount), 1);
  return rows.map((row) => ({
    ...row,
    amount: Math.round(row.amount),
    width: (row.amount / max) * 100,
  }));
}
const informationLabels = new Set([
  "付费方式",
  "公网带宽",
  "套餐流量",
  "流量重置时间",
  "服务商创建时间",
  "管理面板",
  "管理面板地址",
  "购买地址",
  "控制台地址",
  "备份情况",
]);
export function serverNotes(notes: string) {
  const rows: { label: string; value: string }[] = [];
  const rest: string[] = [];
  for (const line of notes.split(/\r?\n/)) {
    const match = line.match(/^([^:：]+)[:：]\s*(.+)$/);
    if (match && informationLabels.has(match[1].trim()))
      rows.push({ label: match[1].trim(), value: match[2] });
    else rest.push(line);
  }
  return { rows, text: rest.join("\n").trim() };
}
export function webLink(value: string): string | undefined {
  try {
    const url = new URL(value);
    if (url.protocol === "https:" || url.protocol === "http:") return url.href;
  } catch {
    return;
  }
}
