import type { Payment, RenewalEvent } from "./models";

export function latestPayments(payments: Payment[]) {
  const latest = new Map<string, Payment>();
  for (const payment of payments) {
    const current = latest.get(payment.server_id);
    if (!current || payment.paid_on > current.paid_on ||
      (payment.paid_on === current.paid_on && payment.created_at > current.created_at))
      latest.set(payment.server_id, payment);
  }
  return latest;
}

export interface RenewalTask {
  serverId: string;
  name: string;
  deadlines: RenewalEvent[];
}
export type ReminderFilter = "all" | "overdue" | "week";

export function renewalTasks(events: RenewalEvent[]): RenewalTask[] {
  const grouped = new Map<string, RenewalTask>();
  for (const event of events) {
    if (event.days > 30) continue;
    let task = grouped.get(event.server_id);
    if (!task) {
      task = { serverId: event.server_id, name: event.name, deadlines: [] };
      grouped.set(event.server_id, task);
    }
    task.deadlines.push(event);
  }
  for (const task of grouped.values())
    task.deadlines.sort((a, b) => a.due_on.localeCompare(b.due_on));
  return [...grouped.values()].sort((a, b) =>
    a.deadlines[0].due_on.localeCompare(b.deadlines[0].due_on) ||
    a.name.localeCompare(b.name, "zh-CN", { numeric: true }),
  );
}
export function filterRenewalTasks(tasks: RenewalTask[], filter: ReminderFilter) {
  return tasks.flatMap((task) => {
    const focus = task.deadlines.find((event) =>
      filter === "all" || (filter === "overdue" ? event.days < 0 : event.days >= 0 && event.days <= 7),
    );
    return focus ? [{ ...task, focus }] : [];
  });
}
