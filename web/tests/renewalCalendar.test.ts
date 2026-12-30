import { test } from "node:test";
import assert from "node:assert/strict";
import { renewalCalendar } from "../src/renewalCalendar.ts";
import type { RenewalEvent } from "../src/models.ts";

const event: RenewalEvent = {
  server_id: "private-asset-id", name: "测试主机", kind: "payment",
  due_on: "2028-02-29", days: 3, auto_renew: true, currency: "EUR", amount_minor: 12345,
};
const stamp = new Date("2028-02-26T00:30:00+08:00");
const ids = (calendar: string) => calendar.match(/^UID:.+/gm);
test("ICS uses day-only deadlines, a UTC stamp, stable unique IDs, and no generated future charges", async () => {
  const events = [event, { ...event, kind: "expiry", due_on: "2028-03-01" }];
  const calendar = await renewalCalendar(events, true, stamp);
  assert.ok(calendar.startsWith("BEGIN:VCALENDAR\r\nVERSION:2.0\r\n"));
  assert.ok(calendar.endsWith("END:VCALENDAR\r\n"));
  assert.equal(calendar.match(/BEGIN:VEVENT/g)?.length, 2);
  assert.ok(calendar.includes("DTSTART;VALUE=DATE:20280229\r\n"));
  assert.ok(calendar.includes("DTSTART;VALUE=DATE:20280301\r\n"));
  assert.ok(calendar.includes("DTSTAMP:20280225T163000Z\r\n"));
  assert.ok(calendar.includes("SUMMARY:服务器付款 · 测试主机\r\n"));
  assert.doesNotMatch(calendar, /RRULE|12345|EUR|private-asset-id/);
  assert.equal(new Set(ids(calendar)).size, 2);
  const anonymous = await renewalCalendar(events, false);
  assert.deepEqual(ids(anonymous), ids(calendar));
  assert.doesNotMatch(anonymous, /测试主机|private-asset-id/);
});
test("calendar folds by UTF-8 octet and escapes names as TEXT without injecting properties", async () => {
  const name = "新加坡🗓️".repeat(7) + ",a;b\\c\r\nATTENDEE:bad\nEND:VEVENT";
  const calendar = await renewalCalendar([{ ...event, name, kind: "renewal" }], true, stamp);
  for (const line of calendar.split("\r\n")) assert.ok(Buffer.byteLength(line) <= 75, line);
  const unfolded = calendar.replaceAll("\r\n ", "");
  assert.ok(unfolded.includes("新加坡🗓️".repeat(7) + "\\,a\\;b\\\\c\\nATTENDEE:bad\\nEND:VEVENT"));
  assert.doesNotMatch(unfolded, /^ATTENDEE:/m);
  assert.equal(unfolded.match(/^END:VEVENT/gm)?.length, 1);
  assert.equal(unfolded.match(/^BEGIN:VEVENT/gm)?.length, 1);
});
