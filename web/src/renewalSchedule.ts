import type { RenewalEvent } from "./models.ts";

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

// Only use UTC for civil date arithmetic. The deadlines are already service-local dates.
export function monthGrid(month: string, events: RenewalEvent[]) {
  const [year, number] = month.split("-").map(Number);
  const offset = (new Date(Date.UTC(year, number - 1, 1)).getUTCDay() + 6) % 7;
  const length = new Date(Date.UTC(year, number, 0)).getUTCDate();
  const byDay = new Map<string, RenewalEvent[]>();
  for (const event of events) {
    const list = byDay.get(event.due_on);
    if (list) list.push(event);
    else byDay.set(event.due_on, [event]);
  }
  const days = Array.from({ length }, (_, index) => {
    const date = month + "-" + String(index + 1).padStart(2, "0");
    return { date, number: index + 1, events: byDay.get(date) ?? [] };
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
