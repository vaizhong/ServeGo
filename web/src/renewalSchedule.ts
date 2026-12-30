import type { Payment, RenewalEvent } from "./models.ts";

// Match the date range accepted by assets.ValidDate.
export const firstMonth = "2000-01";
export const lastMonth = "2200-12";

export function isScheduleMonth(value: string) {
  return /^\d{4}-(0[1-9]|1[0-2])$/.test(value) && value >= firstMonth && value <= lastMonth;
}

export function shiftMonth(month: string, offset: number) {
  const [year, number] = month.split("-").map(Number);
  return new Date(Date.UTC(year, number - 1 + offset, 1)).toISOString().slice(0, 7);
}

export function monthLabel(month: string) {
  return `${month.slice(0, 4)} 年 ${Number(month.slice(5))} 月`;
}

export function eventsInMonth(events: RenewalEvent[], month: string) {
  return events.filter((event) => event.due_on.startsWith(month + "-"));
}

export interface CalendarMark {
  date: string;
  kind: string;
  name: string;
}

// Only use UTC for civil date arithmetic. The dates are already service-local.
export function monthGrid(month: string, items: CalendarMark[]) {
  const [year, number] = month.split("-").map(Number);
  const offset = (new Date(Date.UTC(year, number - 1, 1)).getUTCDay() + 6) % 7;
  const length = new Date(Date.UTC(year, number, 0)).getUTCDate();
  const byDay = new Map<string, CalendarMark[]>();
  for (const item of items) {
    const list = byDay.get(item.date);
    if (list) list.push(item);
    else byDay.set(item.date, [item]);
  }
  const days = Array.from({ length }, (_, index) => {
    const date = month + "-" + String(index + 1).padStart(2, "0");
    const marks = byDay.get(date) ?? [];
    const paid = marks.filter((item) => item.kind === "paid").length;
    return { date, number: index + 1, marks, paid };
  });
  return { offset, days };
}

function chargeType(event: RenewalEvent, period: string | undefined) {
  // Both deadlines carry the same price. Only the payment (or merged renewal) is a charge.
  if (event.kind === "expiry") return "expiry";
  if (period === "free" || period === "usage") return period;
  if (!period || !event.amount_minor) return "missing";
  return "fixed";
}

export function paymentPlan(events: RenewalEvent[], periods: ReadonlyMap<string, string>) {
  const amounts = new Map<string, number>();
  const counts = { fixed: 0, missing: 0, free: 0, usage: 0, expiry: 0 };
  const entries = events.map((event) => {
    const charge = chargeType(event, periods.get(event.server_id));
    counts[charge]++;
    if (charge === "fixed") {
      amounts.set(event.currency, (amounts.get(event.currency) ?? 0) + event.amount_minor);
    }
    return { event, charge };
  });
  const totals = [...amounts].sort(([a], [b]) => a.localeCompare(b));
  return { entries, counts, totals };
}

// A receipt marks a day in the UI but is never a renewal or an exportable reminder.
export function monthlyAgenda(plan: ReturnType<typeof paymentPlan>, receipts: Payment[]) {
  const deadlines = plan.entries.map(({ event, charge }) => ({
    key: event.server_id + "/" + event.kind,
    date: event.due_on, name: event.name, kind: event.kind, charge, source: event,
    overdue: event.days < 0, autoRenew: event.auto_renew,
    canPay: charge !== "expiry" && charge !== "free",
  }));
  const paid = receipts.map((payment) => ({
    key: payment.id, date: payment.paid_on, name: payment.server_name,
    kind: "paid", charge: "paid", source: payment,
    overdue: false, autoRenew: false, canPay: false,
  }));
  return [...deadlines, ...paid].sort((a, b) => a.date.localeCompare(b.date));
}
