import { test } from "node:test";
import assert from "node:assert/strict";
import type { Payment, RenewalEvent } from "../src/models.ts";
import { eventsInMonth, monthGrid, monthLabel, monthlyAgenda, paymentPlan, shiftMonth } from "../src/renewalSchedule.ts";
import { renewalCalendar } from "../src/renewalCalendar.ts";

function event(id: string, date: string, fields: Partial<RenewalEvent> = {}): RenewalEvent {
  return {
    server_id: id, name: id, kind: "payment", due_on: date, days: 53,
    auto_renew: false, currency: "USD", amount_minor: 650, ...fields,
  };
}

test("calendar weeks start on Monday and month moves never inherit a day of month", () => {
  assert.equal(shiftMonth("2026-12", 1), "2027-01");
  assert.equal(shiftMonth("2027-01", -1), "2026-12");
  assert.equal(monthLabel("2027-01"), "2027 年 1 月");
  assert.equal(monthGrid("2027-02", []).offset, 0); // Monday
  assert.equal(monthGrid("2026-11", []).offset, 6); // Sunday
  assert.equal(monthGrid("2027-01", []).days.length, 31);
  assert.equal(monthGrid("2100-02", []).days.length, 28);
});

test("the leap day cell contains all its dates in server order", () => {
  const payment = event("sg", "2028-02-29");
  const expiry = event("hk", "2028-02-29", { kind: "expiry" });
  const items = monthlyAgenda(paymentPlan([payment, expiry], new Map([["sg", "monthly"]])), []);
  const grid = monthGrid("2028-02", items);
  assert.equal(grid.offset, 1);
  assert.equal(grid.days.length, 29);
  assert.deepEqual(grid.days[28], { date: "2028-02-29", number: 29, marks: items, paid: 0 });
  assert.deepEqual(grid.days[28].marks.map((m) => m.name), ["sg", "hk"]);
  assert.deepEqual(grid.days[27].marks, []);
});

test("paid markers on the same day as a reminder never settle, duplicate or leak into that reminder", async () => {
  const events = [event("sg", "2028-02-29", { kind: "renewal" })];
  const plan = paymentPlan(events, new Map([["sg", "monthly"]]));
  const receipt = { id: "actual", server_id: "sg", server_name: "sg", currency: "USD", paid_on: "2028-02-29",
    amount_minor: 600, note: "private invoice" } as Payment;
  const items = monthlyAgenda(plan, [receipt, { ...receipt, id: "prior", paid_on: "2028-02-25" }]);
  assert.deepEqual(items.map((item) => item.charge), ["paid", "fixed", "paid"]);
  const grid = monthGrid("2028-02", items);
  assert.equal(grid.days[24].paid, 1);
  assert.equal(grid.days[28].paid, 1);
  assert.equal(grid.days[28].marks.length, 2);
  assert.deepEqual(plan.totals, [["USD", 650]]);
  const exported = await renewalCalendar(events, false);
  assert.equal(exported.match(/BEGIN:VEVENT/g)?.length, 1);
  assert.doesNotMatch(exported, /20280225|private invoice|actual|实付/);
});

test("only payments and merged renewals contribute one exact price per currency", () => {
  const periods = new Map([["sg", "monthly"], ["hk", "yearly"], ["sh", "quarterly"], ["jp", "semiannual"]]);
  const events = [
    event("sg", "2027-01-01", { days: -1 }),
    event("sg", "2027-01-04", { kind: "expiry" }),
    event("hk", "2027-01-04", { kind: "renewal", amount_minor: 99, auto_renew: true }),
    event("sh", "2027-01-07", { amount_minor: 19800, currency: "CNY" }),
    event("jp", "2027-01-07", { amount_minor: 1234, currency: "JPY" }),
  ];
  const plan = paymentPlan(events, periods);
  assert.deepEqual(plan.totals, [["CNY", 19800], ["JPY", 1234], ["USD", 749]]);
  assert.equal(plan.counts.fixed, 4);
  assert.equal(plan.counts.expiry, 1);
  assert.equal(plan.entries.length, 5);
  assert.equal(plan.entries[2].event.auto_renew, true);
});

test("expiry-only dates, usage budgets, free assets and missing prices stay visible without a charge", () => {
  const periods = new Map([["usage", "usage"], ["free", "free"], ["no-price", "yearly"], ["sg", "monthly"]]);
  const events = [
    event("usage", "2027-02-01", { amount_minor: 9000, kind: "renewal" }),
    event("free", "2027-02-01", { amount_minor: 0 }),
    event("no-price", "2027-02-02", { amount_minor: 0 }),
    event("sg", "2027-02-03", { kind: "expiry" }),
  ];
  const plan = paymentPlan(events, periods);
  assert.deepEqual(plan.entries.map(item => item.charge), ["usage", "free", "missing", "expiry"]);
  assert.deepEqual(plan.counts, { fixed: 0, usage: 1, free: 1, missing: 1, expiry: 1 });
  assert.deepEqual(plan.totals, []);
});

test("monthly export and agenda share exact civil dates beyond the upcoming window, with no recurrence", async () => {
  const events = [
    event("sg", "2026-12-31"),
    event("sg", "2027-01-01", { kind: "expiry" }),
    event("hk", "2027-01-31", { kind: "renewal" }),
    event("other", "2027-02-01"),
  ];
  const dates = eventsInMonth(events, "2027-01");
  assert.deepEqual(dates, [events[1], events[2]]);
  const periods = new Map([["sg", "monthly"], ["hk", "monthly"]]);
  assert.deepEqual(paymentPlan(dates, periods).totals, [["USD", 650]]);
  assert.deepEqual(eventsInMonth(events, "2027-03"), []);
  const file = await renewalCalendar(dates, false);
  assert.deepEqual(file.match(/DTSTART;VALUE=DATE:\d+/g), [
    "DTSTART;VALUE=DATE:20270101", "DTSTART;VALUE=DATE:20270131",
  ]);
  assert.doesNotMatch(file, /RRULE| · |USD/);
});
