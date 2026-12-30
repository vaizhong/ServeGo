import type { RenewalEvent, Server } from "./models";
import { hasMissingPrice } from "./serverPresentation.ts";

export interface ServerSort {
  key: "name" | "date";
  direction: "asc" | "desc";
}
interface ServerFilters {
  query: string;
  status: string;
  provider: string;
  dueOnly: boolean;
  missingPriceOnly: boolean;
  sort: ServerSort;
}
export function matchesServerQuery(server: Server, query: string): boolean {
  const needle = query.trim().toLowerCase();
  return !needle || [
    server.name, server.provider, server.region, server.purpose,
    server.ssh_host, ...server.tags, ...server.addresses.map((address) => address.value),
  ].join(" ").toLowerCase().includes(needle);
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
export function selectServers(
  servers: Server[],
  events: RenewalEvent[],
  filters: ServerFilters,
) {
  const next = nextServerEvents(events);
  const direction = filters.sort.direction === "asc" ? 1 : -1;
  return servers
    .filter((server) => {
      if (filters.status && server.status !== filters.status) return false;
      if (filters.provider && server.provider !== filters.provider) return false;
      if (filters.missingPriceOnly && !hasMissingPrice(server)) return false;
      const event = next.get(server.id);
      if (filters.dueOnly && (!event || event.days > 30)) return false;
      return matchesServerQuery(server, filters.query);
    })
    .sort((a, b) => {
      if (filters.sort.key === "name")
        return direction * a.name.localeCompare(b.name, "zh-CN", { numeric: true });
      const left = next.get(a.id)?.due_on;
      const right = next.get(b.id)?.due_on;
      if (!left && right) return 1;
      if (left && !right) return -1;
      return direction * (left || "").localeCompare(right || "") ||
        a.name.localeCompare(b.name, "zh-CN", { numeric: true });
    });
}
