import type { Payment } from "./models";
import { monthLabel } from "./renewalSchedule.ts";

export function paymentsInPeriod(payments: Payment[], period: string) {
  return period ? payments.filter((payment) => payment.paid_on.startsWith(period)) : payments;
}

export function paymentTotals(payments: Payment[]) {
  const totals = new Map<string, number>();
  for (const payment of payments) {
    totals.set(payment.currency, (totals.get(payment.currency) ?? 0) + payment.amount_minor);
  }
  return [...totals].sort(([a], [b]) => a.localeCompare(b));
}

export function paymentPeriodLabel(period: string) {
  if (!period) return "累计";
  return period.length === 7 ? monthLabel(period) : period + " 年";
}

export function paymentPeriods(payments: Payment[], currentYear: string, selected: string) {
  const recorded = new Set(payments.map((p) => p.paid_on.slice(0, 7)));
  if (selected.length === 7) recorded.add(selected);
  const months = [...recorded].sort().reverse();
  const years = new Set([currentYear, ...months.map((m) => m.slice(0, 4))]);
  if (selected) years.add(selected.slice(0, 4));
  return [...years].sort().reverse().map((year) => ({
    year, months: months.filter((m) => m.startsWith(year)),
  }));
}

export function paymentDates(payment: Pick<Payment, "next_due_on" | "expires_on">) {
  if (payment.next_due_on && payment.next_due_on === payment.expires_on)
    return [{ label: "付款/到期", date: payment.next_due_on }];
  const dates: { label: string; date: string }[] = [];
  if (payment.next_due_on)
    dates.push({ label: "下次付款", date: payment.next_due_on });
  if (payment.expires_on)
    dates.push({ label: "实际到期", date: payment.expires_on });
  return dates;
}
