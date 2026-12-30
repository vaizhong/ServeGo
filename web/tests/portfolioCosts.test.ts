import { test } from "node:test";
import assert from "node:assert/strict";
import { portfolioCosts } from "../src/serverPresentation.ts";
import type { ServerInput } from "../src/models.ts";
const server = (currency: string, amount: number, period = "monthly", status = "active") => ({
  status, billing: { currency, amount_minor: amount, period },
}) as ServerInput;

test("budgets keep currencies separate and annualize each billing cycle before rounding", () => {
  const costs = portfolioCosts([
    server("USD", 3500, "yearly"), server("USD", 899), server("CNY", 6950, "yearly"),
    server("USD", 0, "free"), server("USD", 99999, "monthly", "archived"),
  ]);
  assert.equal(costs.state, "known");
  assert.equal(costs.active, 4);
  assert.equal(costs.free, 1);
  assert.deepEqual(costs.budgets, [
    { currency: "CNY", annual: 6950, monthly: 579 },
    { currency: "USD", annual: 14288, monthly: 1191 },
  ]);
});
test("empty and all-free portfolios remain distinct without inventing a currency total", () => {
  assert.equal(portfolioCosts([]).state, "empty");
  assert.equal(portfolioCosts([server("USD", 100, "monthly", "archived")]).state, "empty");
  const free = portfolioCosts([server("USD", 0, "free"), server("CNY", 0, "free")]);
  assert.equal(free.state, "free");
  assert.equal(free.free, 2);
  assert.deepEqual(free.budgets, []);
});
test("unknown fees are counted as incomplete instead of free or zero expense", () => {
  const missing = portfolioCosts([server("USD", 0), server("CNY", 0, "free")]);
  assert.equal(missing.state, "missing");
  assert.equal(missing.missing, 1);
  assert.equal(missing.free, 1);
  assert.deepEqual(missing.budgets, []);
  const partial = portfolioCosts([server("USD", 900), server("USD", 0)]);
  assert.equal(partial.state, "known");
  assert.equal(partial.missing, 1);
  assert.equal(partial.budgets[0].monthly, 900);
});
