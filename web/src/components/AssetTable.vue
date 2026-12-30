<script setup lang="ts">
import { computed } from "vue";
import { ArrowDown, ArrowUp, ArrowUpDown, Copy, Server as ServerIcon } from "@lucide/vue";
import type { RenewalEvent, Server } from "../models";
import { eventNames, money, remaining } from "../format";
import { monthlyCost } from "../serverPresentation";
import { nextServerEvents, type ServerSort } from "../serverList";
const props = defineProps<{
  servers: Server[];
  events: RenewalEvent[];
  sort: ServerSort;
}>();
const emit = defineEmits<{
  open: [id: string];
  copy: [value: string];
  sort: [key: ServerSort["key"]];
}>();
const nextEvents = computed(() => nextServerEvents(props.events));
function ariaSort(key: ServerSort["key"]) {
  return props.sort.key !== key ? "none" : props.sort.direction === "asc" ? "ascending" : "descending";
}
const rows = computed(() =>
  props.servers.map((server) => ({
    server,
    event: nextEvents.value.get(server.id),
    monthly: monthlyCost(server),
  })),
);
</script>
<template>
  <div class="table-wrap">
    <table class="asset-register">
      <thead>
        <tr>
          <th scope="col" :aria-sort="ariaSort('name')">
            <button class="sort-button" @click="emit('sort', 'name')">
              服务器名称<component
                :is="sort.key !== 'name' ? ArrowUpDown : sort.direction === 'asc' ? ArrowUp : ArrowDown"
                :size="12"
              />
            </button>
          </th>
          <th>地区</th>
          <th>IP / 主机</th>
          <th>服务商</th>
          <th>配置</th>
          <th>用途</th>
          <th class="amount-heading">月均费用</th>
          <th scope="col" :aria-sort="ariaSort('date')">
            <button class="sort-button" @click="emit('sort', 'date')">
              到期 / 续费<component
                :is="sort.key !== 'date' ? ArrowUpDown : sort.direction === 'asc' ? ArrowUp : ArrowDown"
                :size="12"
              />
            </button>
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="{ server, event, monthly } in rows" :key="server.id">
          <td data-label="服务器" class="register-name">
            <button
              class="asset-name"
              :title="server.name"
              :aria-label="`查看 ${server.name} 详情`"
              @click="emit('open', server.id)"
            >
              <ServerIcon :size="15" aria-hidden="true" /><span>{{ server.name }}</span>
            </button>
            <span v-if="server.status === 'archived'" class="archived-label">已归档</span>
          </td>
          <td data-label="地区" class="register-region">
            <span class="short-value" :title="server.region">{{
              server.region || "—"
            }}</span>
          </td>
          <td data-label="IP / 主机" class="register-address">
            <div class="register-ip">
              <code :title="server.ssh_host">{{
                server.ssh_host || server.addresses[0]?.value || "—"
              }}</code><button
                v-if="server.ssh_host || server.addresses.length"
                class="icon-button"
                aria-label="复制地址"
                @click="
                  emit('copy', server.ssh_host || server.addresses[0].value)
                "
              >
                <Copy :size="13" />
              </button>
            </div>
          </td>
          <td data-label="服务商" class="register-provider">
            <span class="short-value" :title="server.provider">{{
              server.provider || "—"
            }}</span>
          </td>
          <td data-label="配置" class="register-config">
            <span>{{ server.cpu ? `${server.cpu}C` : ""
            }}{{ server.memory_mb ? `${server.memory_mb / 1024}G` : ""
            }}<span v-if="!server.cpu && !server.memory_mb">未填写</span
            ><small v-if="server.disk_gb"> / {{ server.disk_gb }}G</small></span>
          </td>
          <td data-label="用途" class="register-purpose">
            <span class="short-value" :title="server.purpose">{{
              server.purpose || "—"
            }}</span>
          </td>
          <td data-label="月均费用" class="register-amount">
            <span>{{
              server.billing.period === 'free' ? '免费' : monthly === undefined
                ? "待补充"
                : money(Math.round(monthly), server.billing.currency)
            }}<small v-if="monthly !== undefined && server.billing.period !== 'free'">{{
              server.billing.currency
            }}</small></span>
          </td>
          <td data-label="到期 / 续费" class="register-deadline">
            <div v-if="event" class="register-date">
              <span>{{ event.due_on }}</span>
              <small :class="{ 'due-soon': event.days <= 7, overdue: event.days < 0 }">
                {{ eventNames[event.kind] }} · {{ remaining(event.days) }}
              </small>
            </div><span v-else>{{
              server.status === "archived" ? "已归档" : "未设置"
            }}</span>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
<style scoped>
.asset-register {
  font-size: 13px;
}
.sort-button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: 0;
  padding: 2px 0;
  background: none;
  font: inherit;
  color: inherit;
}
.sort-button svg { color: #a4afbd; }
th[aria-sort]:not([aria-sort="none"]) .sort-button svg { color: var(--accent-strong); }
.sort-button:hover { color: var(--accent-strong); }
.amount-heading, .register-amount { text-align: right; }
.archived-label { display: block; font-size: 10px; color: var(--muted); }
.asset-register th {
  font-size: 12px;
  font-weight: 600;
  background: #f6f9f9;
  color: #455a63;
  padding: 10px 12px;
}
.asset-register td {
  font-size: 13px;
  padding: 10px 12px;
  line-height: 1.4;
  font-variant-numeric: tabular-nums;
  color: #263b45;
  vertical-align: middle;
}
.asset-register th:first-child,
.asset-register td:first-child {
  padding-left: 16px;
}
.asset-register th:last-child,
.asset-register td:last-child {
  padding-right: 16px;
}
.asset-name {
  display: flex;
  align-items: center;
  gap: 9px;
  max-width: 180px;
  white-space: nowrap;
  text-align: left;
  background: none;
  border: 0;
  padding: 3px 0;
  color: #193b41;
  font-size: 14px;
  font-weight: 600;
}
.asset-name span { overflow: hidden; text-overflow: ellipsis; }
.asset-name svg { color: var(--accent); flex: none; }
.register-amount { font-weight: 550; }
.asset-name:hover {
  text-decoration: underline;
}
.short-value {
  display: block;
  max-width: 100px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.register-ip {
  display: flex;
  align-items: center;
  gap: 5px;
}
.register-ip code {
  font-size: 13px;
  max-width: 135px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.register-ip .icon-button {
  width: 20px;
  height: 20px;
  color: #89929e;
}
.register-config {
  white-space: nowrap;
}
.register-date small {
  display: block;
  color: var(--muted);
  font-size: 11px;
  margin-top: 3px;
  line-height: 1.3;
  font-weight: 400;
}
.register-amount small {
  color: var(--muted);
  font-size: 11px;
  font-weight: 400;
  margin-left: 4px;
}
.register-config small {
  color: #7e8793;
  font-size: 11px;
}
.asset-register .due-soon {
  color: #965612;
}
.asset-register .overdue { color: #af3e33; }
.register-date:has(.due-soon) > span { color: #925112; font-weight: 600; }
.register-date:has(.overdue) > span { color: #ad3b30; }
@media (max-width: 1100px) and (min-width: 701px) {
  .asset-register th,
  .asset-register td {
    padding-inline: 10px;
  }
  .asset-name {
    max-width: 130px;
  }
  .asset-name svg { display: none; }
  .short-value {
    max-width: 90px;
  }
  .register-ip code {
    max-width: 125px;
  }
}
@media (max-width: 700px) {
  .asset-register,
  .asset-register tbody {
    display: block;
  }
  .asset-register thead {
    display: none;
  }
  .asset-register tr {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px 16px;
    padding: 14px;
    border-top: 1px solid #e8ebee;
  }
  .asset-register td,
  .asset-register td:first-child,
  .asset-register td:last-child {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 8px;
    padding: 0;
    border: 0;
    font-size: 12px;
    min-width: 0;
  }
  .asset-register td::before {
    content: attr(data-label);
    font-size: 11px;
    color: #7b8490;
    flex: none;
  }
  .asset-register td:first-child {
    grid-column: 1 / -1;
  }
  .asset-register td:first-child::before {
    display: none;
  }
  .asset-name {
    max-width: 100%;
    font-size: 14px;
    white-space: normal;
    overflow-wrap: anywhere;
    line-height: 1.5;
  }
  .register-amount small {
    margin-left: 4px;
  }
  .short-value {
    max-width: 100%;
    min-width: 0;
  }
  .register-ip code {
    max-width: min(205px, 54vw);
  }
  .register-address { grid-column: 1 / -1; grid-row: 2; }
  .register-region { grid-column: 1; grid-row: 3; }
  .register-provider { grid-column: 2; grid-row: 3; }
  .register-config { grid-column: 1; grid-row: 4; }
  .register-purpose { grid-column: 2; grid-row: 4; }
  .asset-register .register-amount,
  .asset-register td.register-deadline {
    display: block;
    grid-row: 5;
    padding-top: 10px;
    border-top: 1px solid #edf0f4;
    margin-top: 2px;
  }
  .asset-register .register-amount { grid-column: 1; text-align: left; }
  .asset-register .register-deadline { grid-column: 2; text-align: right; }
  .register-amount::before, .register-deadline::before { display: block; margin-bottom: 5px; }
  .register-amount > span { font-size: 13px; font-weight: 550; }
  .register-date { text-align: right; }
}
</style>
