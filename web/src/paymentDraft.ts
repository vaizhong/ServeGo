import type { Billing } from "./models";
import { advanceBillingDate, amountText } from "./format.ts";

export function paymentDraft(billing: Billing, paidOn: string) {
  return {
    amount: billing.amount_minor > 0 || billing.period === "free"
      ? amountText(billing.amount_minor, billing.currency) : "",
    paid_on: paidOn,
    next_due_on: billing.due_on,
    expires_on: billing.expires_on,
    note: "",
  };
}
export function nextRenewalDates(billing: Billing) {
  return {
    next_due_on: billing.due_on ? advanceBillingDate(billing.due_on, billing.period) : "",
    expires_on: billing.expires_on ? advanceBillingDate(billing.expires_on, billing.period) : "",
  };
}
