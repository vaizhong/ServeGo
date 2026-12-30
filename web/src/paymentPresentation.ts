import type { Payment } from "./models";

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
