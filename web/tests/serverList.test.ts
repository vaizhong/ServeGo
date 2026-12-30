import { test } from "node:test";
import assert from "node:assert/strict";
import { matchesServerQuery, nextServerEvents, selectServers, type ServerSort } from "../src/serverList.ts";
import type { RenewalEvent, Server } from "../src/models.ts";

const server = (id: string, values: Partial<Server> = {}) => ({
  id, name: id, status: "active", provider: "Vultr", region: "东京",
  purpose: "Web", ssh_host: "203.0.113.10", tags: [], addresses: [], ...values,
}) as Server;
const event = (id: string, due: string, days: number) => ({
  server_id: id, due_on: due, days, kind: "payment",
}) as RenewalEvent;
const filters = (sort: ServerSort = { key: "date", direction: "asc" }) => ({
  query: "", status: "active", provider: "", dueOnly: false, missingPriceOnly: false, sort,
});

test("date sorting uses each server's earliest event and always puts missing dates last", () => {
  const servers = [server("node-10"), server("node-2"), server("unknown")];
  const events = [event("node-10", "2027-03-01", 70), event("node-2", "2027-02-01", 40), event("node-10", "2027-01-01", 9)];
  assert.equal(nextServerEvents(events).get("node-10")?.due_on, "2027-01-01");
  assert.deepEqual(selectServers(servers, events, filters()).map(s => s.id), ["node-10", "node-2", "unknown"]);
  assert.deepEqual(selectServers(servers, events, filters({ key: "date", direction: "desc" })).map(s => s.id), ["node-2", "node-10", "unknown"]);
  assert.deepEqual(servers.map(s => s.id), ["node-10", "node-2", "unknown"]);
});
test("name sorting orders numbered server names naturally", () => {
  const servers = [server("node-10"), server("node-2")];
  assert.deepEqual(selectServers(servers, [], filters({ key: "name", direction: "asc" })).map(s => s.id), ["node-2", "node-10"]);
});
test("search trims pasted whitespace and matches secondary addresses and tags", () => {
  const servers = [server("node", { addresses: [{ label: "IPv6", value: "2001:db8::8" }], tags: ["Docker"] })];
  assert.equal(selectServers(servers, [], { ...filters(), query: "  2001:DB8::8  " }).length, 1);
  assert.equal(selectServers(servers, [], { ...filters(), query: " docker " }).length, 1);
});

test("shared server search matches region, purpose and every address consistently", () => {
  const value = server("node-1", {
    region: "德国", purpose: "预发布验证", tags: ["Docker"],
    addresses: [{ label: "IPv6", value: "2001:db8::8" }],
  });
  for (const query of ["德国", "预发布", "  2001:DB8::8  ", "docker", "VULTR", "  "])
    assert.equal(matchesServerQuery(value, query), true, query);
  assert.equal(matchesServerQuery(value, "不存在的资产"), false);
});
test("due filter includes overdue dates while respecting provider and asset status", () => {
  const servers = [server("due"), server("overdue"), server("later"), server("archived", { status: "archived" }), server("other", { provider: "Akile" })];
  const events = [event("due", "2027-01-01", 30), event("overdue", "2026-12-01", -11), event("later", "2027-02-01", 31), event("archived", "2027-01-01", 3), event("other", "2027-01-01", 3)];
  assert.deepEqual(selectServers(servers, events, { ...filters(), provider: "Vultr", dueOnly: true }).map(s => s.id), ["overdue", "due"]);
});
test("missing-price filter excludes free assets and respects the asset status selection", () => {
  const base = { currency: "USD", amount_minor: 0, period: "monthly", due_on: "", expires_on: "", auto_renew: false };
  const servers = [
    server("missing", { billing: base }),
    server("free", { billing: { ...base, period: "free" } }),
    server("known", { billing: { ...base, amount_minor: 800 } }),
    server("archived", { status: "archived", billing: base }),
  ];
  assert.deepEqual(selectServers(servers, [], { ...filters(), missingPriceOnly: true }).map(s => s.id), ["missing"]);
});
