import { currencies, parseAmount, periods } from "./format.ts";
import type { Billing } from "./models";

// A change of currency never converts the value or rounds away a fraction.
export function amountForCurrency(value: string, currency: string): string {
  return currencies[currency] === 0 ? value.replace(/^(\d+)\.0+$/, "$1") : value;
}

export function serverAmountMinor(input: string, { period, currency }: Pick<Billing, "period" | "currency">) {
  const value = input.trim();
  if (period === "free" || !value) return 0;
  if (currencies[currency] === 0 && value.includes("."))
    throw new Error(`${currency} 金额只支持整数，请核对后填写`);
  return parseAmount(value, currency);
}

export function annualBudget(minor: number, period: string): number {
  return minor * (12 / periods[period].months);
}
