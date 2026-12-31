import type { RenewalEvent, Server } from "./models";
import { hasMissingPrice } from "./serverPresentation.ts";

export interface ServerSort {
  key: "name" | "date";
  direction: "asc" | "desc";
}
export type DateFilter = "all" | "due" | "overdue" | "undated";
export interface ServerFilters {
  query: string;
  status: Server["status"] | "";
  provider: string;
  region: string;
  period: string;
  date: DateFilter;
  missingPriceOnly: boolean;
}
export function initialFilters(): ServerFilters {
  return {
    query: "", status: "active", provider: "", region: "", period: "",
    date: "all", missingPriceOnly: false,
  };
}

export function hasFilters(f: ServerFilters) {
  return !!(f.query.trim() || f.provider || f.region || f.period || f.missingPriceOnly ||
    f.status !== "active" || f.date !== "all");
}

function terms(query: string) {
  return query.toLowerCase().split(/\s+/).filter(Boolean);
}

function matchesTerms(server: Server, words: string[]) {
  if (!words.length) return true;
  const fields = [
    server.name, server.provider, server.region, server.purpose, server.os,
    server.ssh_host, ...server.tags, ...server.addresses.flatMap((a) => [a.label, a.value]),
  ].join(" ").toLowerCase();
  return words.every((word) => fields.includes(word));
}

export function matchesServerQuery(server: Server, query: string) {
  return matchesTerms(server, terms(query));
}

// Use the same target for the visible value and the copy action.
export function listedAddress(server: Server, query: string) {
  const addresses = server.addresses.slice();
  if (server.ssh_host && !addresses.some((a) => a.value === server.ssh_host)) {
    addresses.unshift({ value: server.ssh_host, label: "" });
  }
  const words = terms(query);
  const exact = addresses.find((a) => words.includes(a.value.toLowerCase()));
  const match = exact
    ?? addresses.find((a) => words.some((word) => a.value.toLowerCase().includes(word)))
    ?? addresses.find((a) => words.some((word) => a.label.toLowerCase().includes(word)));
  return {
    value: match?.value ?? (server.ssh_host || addresses[0]?.value),
    count: addresses.length,
    matched: Boolean(match),
  };
}

export function nextServerEvents(events: RenewalEvent[]) {
  const result = new Map<string, RenewalEvent>();
  for (const event of events) {
    const current = result.get(event.server_id);
    if (!current || event.due_on < current.due_on)
      result.set(event.server_id, event);
  }
  return result;
}

const names = new Intl.Collator("zh-CN", { numeric: true });
export function selectServers(
  servers: Server[],
  next: ReadonlyMap<string, RenewalEvent>,
  filters: ServerFilters,
  sort: ServerSort,
) {
  const words = terms(filters.query);
  const counts = { all: 0, due: 0, overdue: 0, undated: 0 };
  const rows = servers.filter((s) => {
    if (filters.status && s.status !== filters.status) return false;
    if (filters.provider && s.provider !== filters.provider) return false;
    if (filters.region && s.region !== filters.region) return false;
    if (filters.period && s.billing.period !== filters.period) return false;
    if (filters.missingPriceOnly && !hasMissingPrice(s)) return false;
    if (!matchesTerms(s, words)) return false;

    const event = next.get(s.id);
    const active = s.status === "active";
    const due = active && !!event && event.days <= 30;
    const overdue = due && event.days < 0;
    const undated = active && !event;
    counts.all++;
    if (due) counts.due++;
    if (overdue) counts.overdue++;
    if (undated) counts.undated++;
    return filters.date === "all" || { due, overdue, undated }[filters.date];
  });
  const direction = sort.direction === "asc" ? 1 : -1;
  rows.sort((a, b) => {
    if (sort.key === "name") return direction * names.compare(a.name, b.name);
    const left = next.get(a.id)?.due_on;
    const right = next.get(b.id)?.due_on;
    if (!left && right) return 1;
    if (left && !right) return -1;
    return direction * (left || "").localeCompare(right || "") || names.compare(a.name, b.name);
  });
  return { rows, counts };
}
