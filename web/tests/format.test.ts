import { test } from "node:test";
import assert from "node:assert/strict";
import { advanceBillingDate, parseAmount } from "../src/format.ts";

test("amounts retain exact minor units and currency precision", () => {
  assert.equal(parseAmount("0.01", "USD"), 1);
  assert.equal(parseAmount("12.3", "CNY"), 1230);
  assert.equal(parseAmount("12000", "JPY"), 12000);
  assert.throws(() => parseAmount("120.50", "JPY"));
  assert.throws(() => parseAmount("0.001", "USD"));
  assert.throws(() => parseAmount("-1", "USD"));
  assert.throws(() => parseAmount("100000000000000", "USD"));
});

test("renewal dates clamp month ends and preserve leap-year boundaries", () => {
  assert.equal(advanceBillingDate("2027-01-31", "monthly"), "2027-02-28");
  assert.equal(advanceBillingDate("2028-01-31", "monthly"), "2028-02-29");
  assert.equal(advanceBillingDate("2028-02-29", "yearly"), "2029-02-28");
  assert.equal(advanceBillingDate("2026-12-31", "quarterly"), "2027-03-31");
});
