import { test } from "node:test";
import assert from "node:assert/strict";
import { nextRenewalDates, paymentDraft } from "../src/paymentDraft.ts";
import type { Billing } from "../src/models.ts";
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
test("a missing paid price needs explicit input while a free asset retains zero", () => {
  assert.equal(paymentDraft(billing({ amount_minor: 0 }), "2026-12-12").amount, "");
  assert.equal(paymentDraft(billing({ amount_minor: 0, period: "free" }), "2026-12-12").amount, "0.00");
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
