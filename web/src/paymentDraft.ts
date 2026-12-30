import type { Billing, Payment } from "./models";
import { advanceBillingDate, amountText, parseAmount } from "./format.ts";

export function paymentDraft(billing: Billing, paidOn: string) {
  const prefill = billing.period !== "usage" && billing.amount_minor > 0;
  return {
    amount: prefill ? amountText(billing.amount_minor, billing.currency) : "",
    paid_on: paidOn,
    next_due_on: billing.due_on,
    expires_on: billing.expires_on,
    note: "",
  };
}

export function paymentAmount(value: string, currency: string) {
  const minor = parseAmount(value, currency);
  if (minor === 0) throw new Error("实付金额必须大于零");
  return minor;
}

export function matchingPayments(
  history: Payment[], paidOn: string, amount: string, currency: string,
) {
  if (!paidOn || !amount) return 0;
  let minor: number;
  try {
    minor = paymentAmount(amount, currency);
  } catch {
    // An incomplete input cannot match a receipt. Submit reports the amount error.
    return 0;
  }
  return history.filter((p) => p.paid_on === paidOn && p.currency === currency && p.amount_minor === minor).length;
}

export function refreshDraft(draft: ReturnType<typeof paymentDraft>, before: Billing, current: Billing) {
  if (before.currency !== current.currency) draft.amount = "";
  const periodChanged = before.period !== current.period;
  if (periodChanged || before.due_on !== current.due_on) draft.next_due_on = current.due_on;
  if (periodChanged || before.expires_on !== current.expires_on) draft.expires_on = current.expires_on;
}

export function nextRenewalDates(billing: Billing) {
  return {
    next_due_on: billing.due_on ? advanceBillingDate(billing.due_on, billing.period) : "",
    expires_on: billing.expires_on ? advanceBillingDate(billing.expires_on, billing.period) : "",
  };
}
