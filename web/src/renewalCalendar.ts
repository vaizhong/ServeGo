import { eventNames } from "./format.ts";
import type { RenewalEvent } from "./models.ts";

const utf8 = new TextEncoder();

// RFC 5545 §3.1 counts octets, including the space on each continuation line.
function fold(line: string): string {
  let result = "";
  let width = 0;
  for (const character of line) {
    const size = utf8.encode(character).length;
    if (width + size > 75) {
      result += "\r\n ";
      width = 1;
    }
    result += character;
    width += size;
  }
  return result;
}

function textValue(value: string) {
  return value.replace(/[\u0000-\u0008\u000b\u000c\u000e-\u001f\u007f]/g, "")
    .replace(/[\\,;]/g, "\\$&").replace(/\r\n?|\n/g, "\\n");
}

async function identifier(event: RenewalEvent) {
  const key = [event.server_id, event.kind, event.due_on].join("/");
  const digest = await crypto.subtle.digest("SHA-256", utf8.encode(key));
  return Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, "0")).join("");
}

// Use the server's exact active deadlines. DATE has a one-day duration and
// never passes through a browser-local midnight or a generated recurrence.
export async function renewalCalendar(events: RenewalEvent[], names: boolean, now = new Date()) {
  const stamp = now.toISOString().replace(/[-:]/g, "").replace(/\.\d{3}/, "");
  const items = await Promise.all(events.map(async (event) => {
    const title = "服务器" + eventNames[event.kind] + (names ? " · " + event.name : "");
    return [
      "BEGIN:VEVENT",
      "UID:" + await identifier(event),
      "DTSTAMP:" + stamp,
      "DTSTART;VALUE=DATE:" + event.due_on.replaceAll("-", ""),
      "SUMMARY:" + textValue(title),
      "CLASS:PRIVATE",
      "TRANSP:TRANSPARENT",
      "END:VEVENT",
    ];
  }));
  return [
    "BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//ServeGo//VPS Renewals//ZH",
    ...items.flat(), "END:VCALENDAR", "",
  ].map(fold).join("\r\n");
}
