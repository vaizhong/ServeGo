import { test } from "node:test";
import assert from "node:assert/strict";
import { amountForCurrency, annualBudget, serverAmountMinor } from "../src/serverBilling.ts";
import { portfolioCosts } from "../src/serverPresentation.ts";
import type { ServerInput } from "../src/models.ts";

test("a currency change removes only zero decimal places for whole-unit currencies", () => {
  assert.equal(amountForCurrency("0.00", "JPY"), "0");
  assert.equal(amountForCurrency("250.00", "JPY"), "250");
  assert.equal(amountForCurrency("250.75", "JPY"), "250.75");
  assert.equal(amountForCurrency("12.00", "USD"), "12.00");
  assert.throws(() => serverAmountMinor("250.75", { currency: "JPY", period: "yearly" }), /JPY/);
  assert.equal(serverAmountMinor("250", { currency: "JPY", period: "yearly" }), 250);
});

test("missing and free prices persist zero while the typed price remains usable for paid cycles", () => {
  const monthly = { period: "monthly", currency: "USD" };
  assert.equal(serverAmountMinor("  ", monthly), 0);
  assert.equal(serverAmountMinor("89.90", { ...monthly, period: "free" }), 0);
  assert.equal(serverAmountMinor("89.90", monthly), 8990);
  assert.equal(serverAmountMinor(" 12.01 ", monthly), 1201);
  assert.throws(() => serverAmountMinor("89.901", monthly), /金额精度/);
  assert.throws(() => serverAmountMinor("-1", monthly), /金额精度/);
});

test("the editor and portfolio use the same unrounded annual budget per currency", () => {
  for (const [period, annual] of [
    ["yearly", 1001], ["semiannual", 2002], ["quarterly", 4004], ["monthly", 12012], ["usage", 12012],
  ] as const) {
    assert.equal(annualBudget(1001, period), annual);
    const server = { status: "active", billing: { amount_minor: 1001, currency: "USD", period } } as ServerInput;
    assert.deepEqual(portfolioCosts([server]).budgets, [{ currency: "USD", monthly: Math.round(annual / 12), annual }]);
  }
});
