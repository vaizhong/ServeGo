import Papa from "papaparse";
import { amountText, currencies, parseAmount, periods } from "./format.ts";
import type { Server, ServerInput } from "./models.ts";

export type InventoryRow = Omit<ServerInput, "notes" | "addresses" | "ssh_user"> & {
  ips: string[];
};

export interface InventoryRecord {
  line: number;
  data: InventoryRow;
}
export interface InventoryIssue {
  line: number;
  message: string;
}

const columns = {
  name: "名称", provider: "服务商", region: "地区", ips: "IP", ssh_host: "SSH 主机",
  ssh_port: "SSH 端口", purpose: "用途", os: "系统", cpu: "CPU 核数",
  memory_mb: "内存 MB", disk_gb: "磁盘 GB", tags: "标签",
  currency: "币种", amount: "金额", period: "周期", due_on: "下次付款日",
  expires_on: "实际到期日", auto_renew: "自动续费", status: "状态",
};
type Column = keyof typeof columns;
const keys = Object.keys(columns) as Column[];
const maxRows = 100;
export const maxCsvBytes = 512 * 1024;

// Quote the entire record and prefix formula-like text. Escape a literal
// leading apostrophe too, so the extra prefix can be removed on reimport.
const needsPrefix = /^(?:'|[\t\r\n]|\s*[=+\-@＝＋－＠])/u;

function inventoryCells(server: Server): Record<Column, string> {
  const { billing } = server;
  return {
    name: server.name, provider: server.provider, region: server.region,
    ips: server.addresses.map(({ value }) => value).join(";"),
    ssh_host: server.ssh_host, ssh_port: String(server.ssh_port),
    purpose: server.purpose, os: server.os, cpu: String(server.cpu || ""),
    memory_mb: String(server.memory_mb || ""), disk_gb: String(server.disk_gb || ""),
    tags: server.tags.join(","), currency: billing.currency,
    amount: billing.amount_minor ? amountText(billing.amount_minor, billing.currency) : "",
    period: periods[billing.period].label, due_on: billing.due_on, expires_on: billing.expires_on,
    auto_renew: billing.auto_renew ? "是" : "否", status: server.status === "active" ? "使用中" : "已归档",
  };
}

export function inventoryCsv(servers: Server[]): string {
  const rows = servers.map((server) => {
    const cells = inventoryCells(server);
    return keys.map((key) => cells[key]);
  });
  return "\uFEFF" + Papa.unparse([Object.values(columns), ...rows], {
    quotes: true, newline: "\r\n", escapeFormulae: needsPrefix,
  }) + "\r\n";
}

function readColumns(header: string[]): Column[] {
  const seen = new Set<Column>();
  const result = header.map((cell, index) => {
    const name = cell.trim().toLowerCase();
    const key = keys.find((key) => key === name || columns[key].toLowerCase() === name);
    if (!key) throw new Error("第 " + (index + 1) + " 列表头不在模板内，请移除额外列后重试");
    if (seen.has(key)) throw new Error("表头重复：" + columns[key]);
    seen.add(key);
    return key;
  });
  if (!seen.has("name")) throw new Error("表格需要包含「名称」列");
  return result;
}

function integer(text: string, label: string, empty = 0) {
  if (!text) return empty;
  if (!/^\d+$/.test(text) || !Number.isSafeInteger(Number(text)))
    throw new Error(label + "应为非负整数");
  return Number(text);
}

function parseRow(header: Column[], cells: string[]): InventoryRow {
  if (header.length !== cells.length) throw new Error("列数与表头不一致，请检查逗号和引号");
  const values: Partial<Record<Column, string>> = {};
  header.forEach((key, i) => {
    const cell = cells[i];
    values[key] = (cell.startsWith("'") && needsPrefix.test(cell.slice(1)) ? cell.slice(1) : cell).trim();
  });
  if (!values.name) throw new Error("请填写服务器名称");
  if (values.amount && (!values.period || !values.currency))
    throw new Error("填写金额时，请同时指定币种和周期");
  const currency = values.currency?.toUpperCase() || "USD";
  if (!Object.hasOwn(currencies, currency)) throw new Error("币种不在支持范围内");
  const cycle = values.period || "monthly";
  const period = Object.keys(periods).find((key) => key === cycle || periods[key].label === cycle);
  if (!period) throw new Error("周期应为月付、季付、半年付、年付、按量（月预算）或免费");
  const status = values.status || "active";
  if (!["使用中", "已归档", "active", "archived"].includes(status))
    throw new Error("状态应为使用中或已归档");
  const renew = values.auto_renew?.toLowerCase() || "否";
  if (!["是", "否", "true", "false", "1", "0"].includes(renew))
    throw new Error("自动续费应为是或否");
  return {
    name: values.name, provider: values.provider || "", region: values.region || "",
    purpose: values.purpose || "", os: values.os || "",
    cpu: integer(values.cpu || "", "CPU 核数"),
    memory_mb: integer(values.memory_mb || "", "内存 MB"),
    disk_gb: integer(values.disk_gb || "", "磁盘 GB"),
    ssh_host: values.ssh_host || "", ssh_port: integer(values.ssh_port || "", "SSH 端口", 22),
    ips: (values.ips || "").split(/[;；,]/).map((s) => s.trim()).filter(Boolean),
    tags: (values.tags || "").split(/[,，]/).map((s) => s.trim()).filter(Boolean),
    status: status === "已归档" || status === "archived" ? "archived" : "active",
    billing: {
      currency, period, amount_minor: values.amount ? parseAmount(values.amount, currency) : 0,
      due_on: values.due_on || "", expires_on: values.expires_on || "",
      auto_renew: ["是", "true", "1"].includes(renew),
    },
  };
}

export function parseInventoryCsv(text: string) {
  const { data, errors } = Papa.parse<string[]>(text, { delimiter: "," });
  if (errors.length) throw new Error("CSV 格式错误，请检查字段引号和换行");
  if (!data.length || text.includes("\0")) throw new Error("请使用 UTF-8 编码的 CSV 文件");
  const header = readColumns(data[0]);
  const records: InventoryRecord[] = [];
  const issues: InventoryIssue[] = [];
  data.slice(1).forEach((cells, index) => {
    if (cells.every((s) => !s.trim())) return;
    if (records.length + issues.length === maxRows) throw new Error("每批最多导入 100 台，请拆分文件");
    const line = index + 2;
    try {
      records.push({ line, data: parseRow(header, cells) });
    } catch (error) {
      if (!(error instanceof Error)) throw error;
      issues.push({ line, message: error.message });
    }
  });
  if (!records.length && !issues.length) throw new Error("请在表头下方填写至少一台服务器");
  return { records, issues };
}
