import { test } from "node:test";
import assert from "node:assert/strict";
import {
  hasFilters, initialFilters, listedAddress, matchesServerQuery, nextServerEvents,
  selectServers, type ServerFilters, type ServerSort,
} from "../src/serverList.ts";
import type { RenewalEvent, Server } from "../src/models.ts";

const billing = {
  currency: "USD", amount_minor: 0, period: "monthly", due_on: "", expires_on: "", auto_renew: false,
};
const server = (id: string, values: Partial<Server> = {}) => ({
  id, name: id, status: "active", provider: "Vultr", region: "东京",
  purpose: "Web", ssh_host: "203.0.113.10", tags: [], addresses: [], billing, ...values,
}) as Server;
const event = (id: string, due: string, days: number) => ({
  server_id: id, due_on: due, days, kind: "payment",
}) as RenewalEvent;
function select(
  servers: Server[], events: RenewalEvent[], filters: Partial<ServerFilters> = {},
  sort: ServerSort = { key: "date", direction: "asc" },
) {
  return selectServers(servers, nextServerEvents(events), { ...initialFilters(), ...filters }, sort);
}

test("date sorting uses each server's earliest event and always puts missing dates last", () => {
  const servers = [server("node-10"), server("node-2"), server("unknown")];
  const events = [event("node-10", "2027-03-01", 70), event("node-2", "2027-02-01", 40), event("node-10", "2027-01-01", 9)];
  assert.equal(nextServerEvents(events).get("node-10")?.due_on, "2027-01-01");
  assert.deepEqual(select(servers, events).rows.map(s => s.id), ["node-10", "node-2", "unknown"]);
  const reverse = select(servers, events, {}, { key: "date", direction: "desc" });
  assert.deepEqual(reverse.rows.map(s => s.id), ["node-2", "node-10", "unknown"]);
  assert.deepEqual(servers.map(s => s.id), ["node-10", "node-2", "unknown"]);
});

test("name sorting orders numbered server names naturally", () => {
  const servers = [server("node-10"), server("node-2")];
  const result = select(servers, [], {}, { key: "name", direction: "asc" });
  assert.deepEqual(result.rows.map(s => s.id), ["node-2", "node-10"]);
});

test("search matches all terms in any order across public inventory fields", () => {
  const value = server("node-1", {
    region: "德国", purpose: "预发布验证", os: "Debian 12", tags: ["Docker"],
    addresses: [{ label: "内网", value: "2001:db8::8" }], notes: "hidden",
  });
  for (const query of ["德国", "预发布", "  2001:DB8::8  ", "docker", "VULTR", "  ", "内网 \t debian 德国", "Vultr  docker\n预发布"]) {
    assert.ok(matchesServerQuery(value, query), query);
    assert.deepEqual(select([value], [], { query }).rows, [value]);
  }
  for (const query of ["东京", "Docker 东京", "hidden"])
    assert.equal(matchesServerQuery(value, query), false);
});

test("the address displayed and copied tracks the matched IP, hostname or address label", () => {
  const value = server("edge", { addresses: [
    { label: "东京", value: "203.0.113.10" },
    { label: "备用", value: "2001:db8::80" },
    { label: "IPv6", value: "2001:db8::8" },
  ] });
  assert.deepEqual(listedAddress(value, "edge"), { value: "203.0.113.10", count: 3, matched: false });
  assert.deepEqual(listedAddress(value, "东京 2001:DB8::8"), { value: "2001:db8::8", count: 3, matched: true });
  assert.equal(listedAddress(value, "东京 db8::80").value, "2001:db8::80");
  assert.equal(listedAddress(value, "IPv6").value, "2001:db8::8");
  assert.equal(listedAddress({ ...value, ssh_host: "" }, "").value, "203.0.113.10");
  const withHost = { ...value, ssh_host: "node.example.org" };
  assert.deepEqual(listedAddress(withHost, "example"), { value: "node.example.org", count: 4, matched: true });
  assert.deepEqual(listedAddress(server("empty", { ssh_host: "" }), ""), { value: undefined, count: 0, matched: false });
});

test("date counts deduplicate events, include day 30 and stay stable across date tabs", () => {
  const servers = [
    server("due"), server("overdue"), server("today"), server("later"), server("none"),
    server("archived", { status: "archived" }), server("other", { provider: "Akile" }),
  ];
  const events = [
    event("due", "2027-01-31", 30), event("overdue", "2027-01-03", 2), event("overdue", "2026-12-31", -1),
    event("today", "2027-01-01", 0), event("later", "2027-02-01", 31), event("other", "2027-01-04", 3),
  ];
  const scoped = (date: ServerFilters["date"]) => select(servers, events, { provider: "Vultr", date });
  assert.deepEqual(scoped("all").counts, { all: 5, due: 3, overdue: 1, undated: 1 });
  assert.deepEqual(scoped("overdue").counts, scoped("all").counts);
  assert.deepEqual(scoped("due").rows.map(s => s.id), ["overdue", "today", "due"]);
  assert.deepEqual(scoped("overdue").rows.map(s => s.id), ["overdue"]);
  assert.deepEqual(scoped("undated").rows.map(s => s.id), ["none"]);
  assert.deepEqual(select(servers, events, { status: "archived" }).counts, { all: 1, due: 0, overdue: 0, undated: 0 });
  assert.deepEqual(select(servers, events, { status: "", date: "undated" }).rows.map(s => s.id), ["none"]);
});

test("region, provider, payment period and query narrow counts and results together", () => {
  const servers = [
    server("web-1"), server("web-2", { region: "新加坡" }), server("web-3", { provider: "Akile" }),
    server("web-4", { billing: { ...billing, period: "yearly" } }), server("log", { purpose: "日志" }),
  ];
  const filters = { query: "web", region: "东京", period: "monthly", provider: "Vultr" };
  const result = select(servers, [], filters);
  assert.deepEqual(result.rows, [servers[0]]);
  assert.equal(result.counts.all, 1);
  assert.equal(hasFilters(initialFilters()), false);
  assert.equal(hasFilters({ ...initialFilters(), query: "  " }), false);
  for (const patch of [{ date: "due" }, { status: "" }, { missingPriceOnly: true }, filters] as const)
    assert.ok(hasFilters({ ...initialFilters(), ...patch }));
});

test("missing-price filter excludes free assets and respects the asset status selection", () => {
  const servers = [
    server("missing"),
    server("free", { billing: { ...billing, period: "free" } }),
    server("known", { billing: { ...billing, amount_minor: 800 } }),
    server("archived", { status: "archived" }),
  ];
  assert.deepEqual(select(servers, [], { missingPriceOnly: true }).rows.map(s => s.id), ["missing"]);
});
