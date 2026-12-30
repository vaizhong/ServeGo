import { test } from "node:test";
import assert from "node:assert/strict";
import { auditActionLabel, auditRows } from "../src/auditPresentation.ts";
import { timestamp } from "../src/format.ts";
import type { Audit } from "../src/models.ts";
const entries: Audit[] = [
  { id: 3, action: "payment.created", object_id: "node-1", created_at: 300 },
  { id: 2, action: "asset.updated", object_id: "node-1", created_at: 200 },
  { id: 1, action: "credential.revealed", object_id: "credential-123456", created_at: 100 },
];
const servers = [{ id: "node-1", name: "SG-App-01" }];
test("audit search matches localized actions and server names with surrounding whitespace", () => {
  assert.deepEqual(auditRows(entries, servers, "  sg-APP-01  ", "").map(row => row.id), [3, 2]);
  assert.deepEqual(auditRows(entries, servers, "读取凭据", "").map(row => row.id), [1]);
  assert.equal(auditRows(entries, servers, "", "")[0].serverId, "node-1");
});
test("action and text filters work together and keep newest-first order", () => {
  assert.deepEqual(auditRows(entries, servers, "sg-app", "payment.created").map(row => row.id), [3]);
  assert.equal(auditRows(entries, servers, "PAYMENT.CREATED", "asset.updated").length, 0);
  assert.deepEqual(entries.map(row => row.id), [3, 2, 1]);
});
test("unknown actions and object references remain searchable without inventing a server link", () => {
  assert.equal(auditActionLabel("custom.event"), "custom.event");
  const row = auditRows(entries, servers, "credential-123456", "")[0];
  assert.equal(row.objectLabel, "凭据 · credenti");
  assert.equal(row.serverId, undefined);
});
test("full audit timestamps include the year and use the configured timezone", () => {
  const time = Date.UTC(2025, 11, 31, 16, 30) / 1000;
  assert.match(timestamp(time, "Asia/Singapore", true), /2026.*01.*01.*00:30/);
});
