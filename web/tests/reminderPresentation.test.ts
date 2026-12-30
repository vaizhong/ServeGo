import { test } from "node:test";
import assert from "node:assert/strict";
import { filterRenewalTasks, latestPayments, renewalTasks } from "../src/reminderPresentation.ts";
import type { Payment, RenewalEvent } from "../src/models.ts";
const event = (id: string, date: string, days: number, kind = "payment") => ({
  server_id: id, name: id, due_on: date, days, kind,
  amount_minor: 300, currency: "EUR", auto_renew: false,
}) as RenewalEvent;

test("last payment uses the real payment date, then entry time, independently per asset", () => {
  const payment = (id: string, server_id: string, paid_on: string, created_at: number) =>
    ({ id, server_id, paid_on, created_at }) as Payment;
  const history = [
    payment("latest", "sg", "2027-03-01", 20),
    payment("imported_later", "sg", "2027-01-01", 30),
    payment("same_day", "sg", "2027-03-01", 10),
    payment("second", "de", "2026-03-01", 9),
  ];
  const latest = latestPayments(history);
  assert.equal(latest.get("sg")?.id, "latest");
  assert.equal(latest.get("de")?.id, "second");
  assert.equal(latest.get("unknown"), undefined);
});

test("one server has one task while distinct payment and expiry dates stay visible", () => {
  const events = [event("node", "2026-12-15", 3, "expiry"), event("node", "2026-12-10", -2)];
  const tasks = renewalTasks(events);
  assert.equal(tasks.length, 1);
  assert.deepEqual(tasks[0].deadlines.map(e => e.kind), ["payment", "expiry"]);
  assert.equal(events[0].kind, "expiry");
});
test("tasks include overdue and 30-day dates, exclude later dates and sort by earliest date", () => {
  const tasks = renewalTasks([
    event("later", "2027-01-12", 31), event("month", "2027-01-11", 30),
    event("due", "2026-12-12", 0, "renewal"), event("overdue", "2026-12-10", -2),
  ]);
  assert.deepEqual(tasks.map(t => t.serverId), ["overdue", "due", "month"]);
  assert.equal(tasks[1].deadlines.length, 1);
});
test("filters keep today and the seventh day, and preserve mixed overdue and upcoming deadlines", () => {
  const tasks = renewalTasks([
    event("mixed", "2026-12-10", -2), event("mixed", "2026-12-15", 3, "expiry"),
    event("today", "2026-12-12", 0), event("week", "2026-12-19", 7), event("later", "2026-12-20", 8),
  ]);
  assert.deepEqual(filterRenewalTasks(tasks, "overdue").map(t => t.serverId), ["mixed"]);
  assert.deepEqual(filterRenewalTasks(tasks, "week").map(t => t.serverId), ["mixed", "today", "week"]);
  assert.equal(filterRenewalTasks(tasks, "week")[0].deadlines.length, 2);
  assert.equal(filterRenewalTasks(tasks, "week")[0].focus.days, 3);
  assert.equal(filterRenewalTasks(tasks, "overdue")[0].focus.days, -2);
  assert.equal(filterRenewalTasks(tasks, "all")[0].focus.days, -2);
  assert.equal(filterRenewalTasks(tasks, "all").length, 4);
});
