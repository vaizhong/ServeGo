import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import Papa from "papaparse";
import { inventoryCsv, parseInventoryCsv } from "../src/inventoryCsv.ts";
import type { Server } from "../src/models.ts";

const server: Server = {
  id: "internal-id", name: '边缘, "东京"', provider: "测试云", region: "东京",
  addresses: [{ label: "internal-label", value: "192.0.2.11" }, { label: "", value: "2001:db8::1" }],
  os: "Debian", cpu: 2, memory_mb: 2048, disk_gb: 40, tags: ["主站", "备份"],
  purpose: "跨行\n用途", notes: "confidential-note", ssh_user: "private-user",
  ssh_host: "edge.example", ssh_port: 2200, created_at: 1, updated_at: 2, status: "archived",
  billing: { amount_minor: 1599, currency: "USD", period: "yearly", due_on: "2028-02-28", expires_on: "2028-02-29", auto_renew: true },
};

test("the bundled sample imports with independent dates, currencies and dual-stack addresses", () => {
  const sample = readFileSync(new URL("../../examples/servers.csv", import.meta.url), "utf8");
  const { records, issues } = parseInventoryCsv(sample);
  assert.deepEqual(issues, []);
  assert.equal(records.length, 3);
  assert.deepEqual(records[0].data.ips, ["198.51.100.24", "2001:db8::24"]);
  assert.deepEqual(records[0].data.billing, {
    amount_minor: 880, currency: "JPY", period: "monthly", auto_renew: true,
    due_on: "2028-02-28", expires_on: "2028-02-29",
  });
  assert.equal(records[2].data.billing.amount_minor, 2750);
});

test("inventory CSV preserves money, dates, IPs and quoted Unicode without internal fields", () => {
  const csv = inventoryCsv([server]);
  assert.ok(csv.startsWith("\uFEFF"));
  assert.doesNotMatch(csv, /internal-id|internal-label|confidential-note|private-user|ssh_user|notes/);
  const { records, issues } = parseInventoryCsv(csv);
  const { id, notes, ssh_user, addresses, created_at, updated_at, ...inventory } = server;
  assert.deepEqual(issues, []);
  assert.deepEqual(records, [{ line: 2, data: { ...inventory, ips: ["192.0.2.11", "2001:db8::1"] } }]);
});

test("CSV quotes formula-like text as text, including leading spaces and fullwidth variants", () => {
  for (const name of ["=2+2", "+1", "-1", "@A", "  =A1", "\tA", "＝1", "＋1", "－1", "＠a", "'=1", "'literal"]) {
    const csv = inventoryCsv([{ ...server, name }]);
    assert.equal(Papa.parse<string[]>(csv, { delimiter: "," }).data[1][0], "'" + name);
    assert.equal(parseInventoryCsv(csv).records[0].data.name, name.trim());
  }
});

test("Chinese and English columns work in any order, defaulting only missing fields", () => {
  const text = "period,名称,currency,amount,IP,状态,自动续费\n月付,web,JPY,1800,192.0.2.1,使用中,true\n免费,lab,,,,,";
  const { records, issues } = parseInventoryCsv(text);
  assert.deepEqual(issues, []);
  assert.equal(records[0].data.billing.amount_minor, 1800);
  assert.equal(records[0].data.billing.auto_renew, true);
  assert.equal(records[1].data.billing.period, "free");
  assert.equal(records[1].data.billing.amount_minor, 0);
  assert.equal(records[1].data.ssh_port, 22);
  assert.equal(parseInventoryCsv("name\nedge").records[0].data.billing.period, "monthly");
  assert.throws(() => parseInventoryCsv(inventoryCsv([])), /至少一台/);
});

test("reject unknown or repeated columns and malformed or oversized files", () => {
  assert.throws(() => parseInventoryCsv("名称,password\nedge,ignored"), /第 2 列/);
  assert.throws(() => parseInventoryCsv("名称,name\nedge,edge"), /重复/);
  assert.throws(() => parseInventoryCsv("服务商\ncloud"), /名称/);
  assert.throws(() => parseInventoryCsv('name\n"unclosed'), /格式/);
  assert.throws(() => parseInventoryCsv("name\n" + "node\n".repeat(101)), /100/);
  assert.equal(parseInventoryCsv("name\n" + "node\n".repeat(100)).records.length, 100);
});

test("report broken rows without coercing amounts, periods, ports, states or renewal flags", () => {
  const csv = [
    "name,amount,currency,period,ssh_port,status,auto_renew",
    "a,1.2,JPY,月付,22,,", "", "b,4,,monthly,22,,", "c,1,USD,每三天,22,,",
    "d,0,USD,free,0x16,,", "e,8,USD,monthly,22,暂停,", "f,8,USD,monthly,22,,可能",
    "g,1,USD", "h,1.23,EUR,monthly,22,archived,0",
  ].join("\n");
  const { issues, records } = parseInventoryCsv(csv);
  assert.deepEqual(issues.map((issue) => issue.line), [2, 4, 5, 6, 7, 8, 9]);
  assert.equal(records.length, 1);
  assert.equal(records[0].data.billing.amount_minor, 123);
  assert.equal(records[0].line, 10);
});
