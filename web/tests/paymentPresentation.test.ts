import { test } from "node:test";
import assert from "node:assert/strict";
import { paymentDates } from "../src/paymentPresentation.ts";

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
