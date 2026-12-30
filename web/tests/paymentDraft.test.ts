import { test } from "node:test";
import assert from "node:assert/strict";
import { matchingPayments, nextRenewalDates, paymentAmount, paymentDraft, refreshDraft } from "../src/paymentDraft.ts";
import type { Billing, Payment } from "../src/models.ts";
const billing = (values: Partial<Billing> = {}): Billing => ({
  currency: "EUR", amount_minor: 300, period: "monthly",
  due_on: "2027-01-31", expires_on: "2027-02-02", auto_renew: false, ...values,
});

test("renewal advances the two known dates independently and respects month ends", () => {
  assert.deepEqual(nextRenewalDates(billing()), {
    next_due_on: "2027-02-28", expires_on: "2027-03-02",
  });
});
test("expiry-only and payment-only renewals keep the other date unknown", () => {
  assert.deepEqual(nextRenewalDates(billing({ due_on: "", expires_on: "2027-05-04", period: "yearly" })), {
    next_due_on: "", expires_on: "2028-05-04",
  });
  assert.deepEqual(nextRenewalDates(billing({ expires_on: "" })), {
    next_due_on: "2027-02-28", expires_on: "",
  });
  assert.deepEqual(nextRenewalDates(billing({ due_on: "", expires_on: "" })), {
    next_due_on: "", expires_on: "",
  });
});
test("a missing price and a free asset never prefill a zero receipt", () => {
  assert.equal(paymentDraft(billing({ amount_minor: 0 }), "2026-12-12").amount, "");
  assert.equal(paymentDraft(billing({ amount_minor: 0, period: "free" }), "2026-12-12").amount, "");
  assert.throws(() => paymentAmount("0.00", "EUR"), /大于零/);
  assert.throws(() => paymentAmount("1.20", "JPY"), /精度/);
});
test("a usage budget is never entered as an actual charge", () => {
  const usage = billing({ period: "usage", amount_minor: 480 });
  assert.equal(paymentDraft(usage, "2026-12-12").amount, "");
  assert.equal(usage.amount_minor, 480);
});
test("each draft starts with the latest saved billing information and no previous note", () => {
  const first = paymentDraft(billing(), "2026-12-12");
  first.note = "previous payment";
  first.amount = "9.00";
  const next = paymentDraft(billing({ amount_minor: 500, due_on: "2027-02-28" }), "2026-12-13");
  assert.equal(next.amount, "5.00");
  assert.equal(next.next_due_on, "2027-02-28");
  assert.equal(next.paid_on, "2026-12-13");
  assert.equal(next.note, "");
});

test("same-server receipts only match the same day, currency and exact minor amount", () => {
  const receipt = { amount_minor: 650, paid_on: "2026-12-12", currency: "USD" } as Payment;
  const history = [receipt, { ...receipt, note: "second" }, { ...receipt, amount_minor: 651 },
    { ...receipt, paid_on: "2026-12-13" }, { ...receipt, currency: "CAD" }];
  assert.equal(matchingPayments(history, "2026-12-12", "6.5", "USD"), 2);
  assert.equal(matchingPayments(history, "2026-12-12", "06.50", "USD"), 2);
  assert.equal(matchingPayments(history, "2026-12-13", "6.50", "USD"), 1);
  assert.equal(matchingPayments(history, "2026-12-12", "6.50", "CAD"), 1);
  assert.equal(matchingPayments(history, "2026-12-12", "6.", "USD"), 0);
  assert.equal(matchingPayments(history, "2026-12-12", "6.509", "USD"), 0);
});

test("refreshing a stale bill keeps the receipt draft but never transfers an amount to another currency", () => {
  const original = billing();
  const draft = paymentDraft(original, "2027-01-01");
  draft.amount = "6.88";
  draft.note = "paid at counter";
  draft.expires_on = "2027-03-12";
  const current = billing({ due_on: "2027-02-28" });
  refreshDraft(draft, original, current);
  assert.deepEqual(draft, {
    amount: "6.88", paid_on: "2027-01-01", next_due_on: "2027-02-28",
    expires_on: "2027-03-12", note: "paid at counter",
  });
  refreshDraft(draft, current, { ...current, period: "yearly" });
  assert.equal(draft.expires_on, current.expires_on);
  refreshDraft(draft, current, billing({ currency: "JPY", expires_on: "" }));
  assert.equal(draft.amount, "");
  assert.equal(draft.expires_on, "");
});
