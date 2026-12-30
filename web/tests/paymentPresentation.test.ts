import { test } from "node:test";
import assert from "node:assert/strict";
import { paymentDates, paymentPeriodLabel, paymentPeriods, paymentsInPeriod, paymentTotals } from "../src/paymentPresentation.ts";
import type { Payment } from "../src/models.ts";

test("identical payment and expiry dates occupy one clearly labelled line", () => {
  assert.deepEqual(paymentDates({ next_due_on: "2027-01-31", expires_on: "2027-01-31" }), [
    { label: "付款/到期", date: "2027-01-31" },
  ]);
});

test("independent payment and expiry dates both remain visible", () => {
  assert.deepEqual(paymentDates({ next_due_on: "2027-01-01", expires_on: "2027-01-03" }), [
    { label: "下次付款", date: "2027-01-01" },
    { label: "实际到期", date: "2027-01-03" },
  ]);
});

test("a missing payment date cannot hide an expiry date or manufacture a new one", () => {
  assert.deepEqual(paymentDates({ next_due_on: "", expires_on: "2028-05-04" }), [
    { label: "实际到期", date: "2028-05-04" },
  ]);
  assert.deepEqual(paymentDates({ next_due_on: "2027-07-12", expires_on: "" }), [
    { label: "下次付款", date: "2027-07-12" },
  ]);
  assert.deepEqual(paymentDates({ next_due_on: "", expires_on: "" }), []);
});

test("the period heading distinguishes all payments from a year or month", () => {
  assert.equal(paymentPeriodLabel(""), "累计");
  assert.equal(paymentPeriodLabel("2025"), "2025 年");
  assert.equal(paymentPeriodLabel("2026-02"), "2026 年 2 月");
});

test("monthly totals follow paid dates, never the next due date, add all pages in original currency", () => {
  const record = { paid_on: "2026-12-31", next_due_on: "2027-01-05", amount_minor: 650, currency: "USD" } as Payment;
  const history = [...Array<Payment>(12).fill(record), { ...record, currency: "JPY", amount_minor: 1000 },
    { ...record, paid_on: "2027-01-01" }];
  assert.deepEqual(paymentTotals(paymentsInPeriod(history, "2026-12")), [["JPY", 1000], ["USD", 7800]]);
  assert.deepEqual(paymentTotals(paymentsInPeriod(history, "2027")), [["USD", 650]]);
  assert.deepEqual(paymentTotals(paymentsInPeriod(history, "")), [["JPY", 1000], ["USD", 8450]]);
  assert.deepEqual(paymentPeriods(history, "2028", "2025-12"), [
    { year: "2028", months: [] }, { year: "2027", months: ["2027-01"] },
    { year: "2026", months: ["2026-12"] }, { year: "2025", months: ["2025-12"] },
  ]);
});
