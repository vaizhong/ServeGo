<script setup lang="ts">
import { computed } from "vue";
import { ArrowDown, ArrowUp, ArrowUpDown, Copy, CreditCard, Server as ServerIcon } from "@lucide/vue";
import type { RenewalEvent, Server } from "../models";
import { eventNames, money, periods, providerRegion, remaining } from "../format";
import { monthlyCost } from "../serverPresentation";
import { listedAddress, type ServerSort } from "../serverList";

const props = defineProps<{
  servers: Server[];
  nextEvents: ReadonlyMap<string, RenewalEvent>;
  sort: ServerSort;
  query: string;
}>();
const emit = defineEmits<{
  open: [id: string];
  copy: [value: string];
  pay: [id: string];
  sort: [key: ServerSort["key"]];
}>();
const rows = computed(() =>
  props.servers.map((server) => {
    const monthly = monthlyCost(server);
    return {
      server,
      event: props.nextEvents.get(server.id),
      address: listedAddress(server, props.query),
      cost: monthly === undefined ? "" : money(Math.round(monthly), server.billing.currency),
    };
  }),
);
function ariaSort(key: ServerSort["key"]) {
  return props.sort.key !== key ? "none" : props.sort.direction === "asc" ? "ascending" : "descending";
}
function openRow(event: MouseEvent, id: string) {
  if ((event.target as Element).closest("button") || !window.getSelection()?.isCollapsed) return;
  emit("open", id);
}
</script>

<template>
  <table class="asset-register" aria-label="服务器资产列表">
    <thead>
      <tr>
        <th scope="col" :aria-sort="ariaSort('name')">
          <button class="sort-button" @click="emit('sort', 'name')">
            服务器名称<component
              :is="sort.key !== 'name' ? ArrowUpDown : sort.direction === 'asc' ? ArrowUp : ArrowDown"
              :size="13" />
          </button>
        </th>
        <th class="register-provider">服务商 / 地区</th>
        <th class="register-address">IP / 主机</th>
        <th class="register-config">配置</th>
        <th class="register-amount">月均费用</th>
        <th class="register-deadline" scope="col" :aria-sort="ariaSort('date')">
          <button class="sort-button" @click="emit('sort', 'date')">
            付款 / 到期<component
              :is="sort.key !== 'date' ? ArrowUpDown : sort.direction === 'asc' ? ArrowUp : ArrowDown"
              :size="13" />
          </button>
        </th>
        <th class="register-action"><span class="sr-only">快捷操作</span></th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="{ server, event, address, cost } in rows" :key="server.id"
        :class="{ archived: server.status === 'archived' }" @click="openRow($event, server.id)">
        <td class="register-name">
          <div class="identity">
            <span class="node-icon"><ServerIcon :size="17" aria-hidden="true" /></span>
            <div class="identity-text">
              <button class="asset-name" :title="server.name" :aria-label="`查看 ${server.name} 详情`"
                @click="emit('open', server.id)">{{ server.name }}</button>
              <small v-if="server.purpose" class="purpose" :title="server.purpose">{{ server.purpose }}</small>
              <small class="location" :title="providerRegion(server) || server.purpose">{{ providerRegion(server) || server.purpose }}</small>
            </div>
          </div>
        </td>
        <td class="register-provider">
          <span class="short-value" :title="server.provider">{{ server.provider || "—" }}</span>
          <small v-if="server.region" :title="server.region">{{ server.region }}</small>
        </td>
        <td class="register-address">
          <div v-if="address.value" class="register-ip">
            <button class="copy-address" :class="{ matched: address.matched }"
              :title="'复制 ' + address.value" :aria-label="`复制地址 ${address.value}`"
              @click="emit('copy', address.value)">
              <code>{{ address.value }}</code><Copy :size="14" />
            </button>
            <button v-if="address.count > 1" class="more-addresses"
              :aria-label="`查看 ${server.name} 的全部 ${address.count} 个地址`"
              title="查看全部地址" @click="emit('open', server.id)">+{{ address.count - 1 }}</button>
          </div>
          <span v-else class="muted">未填地址</span>
        </td>
        <td class="register-config">
          <template v-if="server.cpu || server.memory_mb || server.disk_gb">
            <span v-if="server.cpu">{{ server.cpu }} 核</span>
            <span v-if="server.memory_mb">{{ server.cpu ? ' · ' : '' }}{{ server.memory_mb / 1024 }} GB</span>
            <small v-if="server.disk_gb">{{ server.disk_gb }} GB 硬盘</small>
          </template>
          <span v-else class="muted">—</span>
        </td>
        <td class="register-amount">
          <span v-if="server.billing.period === 'free'" class="muted">免费</span>
          <template v-else>
            <strong v-if="cost" :class="{ 'long-amount': cost.length > 12 }">
              <span class="amount-type">{{ server.billing.period === 'usage' ? '月预算' : '月均' }}</span>
              <b>{{ cost }}</b> <span>{{ server.billing.currency }}</span>
            </strong>
            <span v-else class="need-price">费用待补</span>
            <small>{{ server.billing.period === 'usage' ? '按量预算' : periods[server.billing.period].label }}</small>
          </template>
        </td>
        <td class="register-deadline">
          <span v-if="server.status === 'archived'" class="muted">已归档</span>
          <div v-else-if="event" class="register-date"
            :class="{ late: event.days < 0, soon: event.days >= 0 && event.days <= 7 }">
            <time :datetime="event.due_on">{{ event.due_on }}</time>
            <small>{{ eventNames[event.kind] }} · {{ remaining(event.days) }}</small>
          </div>
          <span v-else class="muted">未设日期</span>
        </td>
        <td class="register-action">
          <button v-if="server.status === 'active' && server.billing.period !== 'free'"
            class="quick-pay" :aria-label="`为 ${server.name} 登记付款`" title="登记付款" @click="emit('pay', server.id)">
            <CreditCard :size="15" /><span>登记付款</span>
          </button>
          <button v-else class="more-link" @click="emit('open', server.id)">详情</button>
        </td>
      </tr>
    </tbody>
  </table>
</template>

<style scoped>
.asset-register {
  table-layout: fixed;
  white-space: normal;
  font-variant-numeric: tabular-nums;
}
.asset-register th, .asset-register td { padding: 12px 10px; overflow-wrap: anywhere; }
.asset-register th { color: #526575; background: #f6f9f9; font-weight: 550; white-space: nowrap; }
.asset-register td { color: #243b46; font-size: 13px; line-height: 1.45; }
.asset-register tr > :first-child { padding-left: 18px; }
.asset-register tr > :last-child { padding-right: 18px; }
.asset-register tbody tr { cursor: pointer; transition: background 120ms; }
.asset-register tbody tr:focus-within { background: #f5faf9; }
.asset-register button { background: none; padding: 0; border: 0; border-radius: 5px; }
.sort-button, .asset-register .copy-address, .register-ip, .identity, .quick-pay {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.sort-button { color: inherit; font: inherit; }
.sort-button svg { color: #8d9ba8; }
th[aria-sort]:not([aria-sort="none"]) .sort-button svg, .sort-button:hover { color: var(--accent-strong); }
.identity { gap: 11px; }
.node-icon {
  width: 34px; height: 34px; flex: none; display: grid; place-items: center;
  border-radius: 9px; background: #e9f4f2; color: #187667;
}
.archived .node-icon { background: #f1f3f6; color: #727f8a; }
.identity-text { min-width: 0; }
.asset-name, .short-value, .asset-register td small, .copy-address code {
  display: block; max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.asset-name { color: #153843; font-size: 14px; font-weight: 650; text-align: left; }
.asset-name:hover { color: var(--accent-strong); text-decoration: underline; }
.asset-register td small { font-size: 12px; color: var(--muted); margin-top: 3px; }
.asset-register td .location { display: none; }
.register-provider { width: 14%; }
.register-address { width: 19%; }
.register-ip { gap: 5px; }
.copy-address { color: #36505f; min-height: 32px; text-align: left; }
.copy-address code { font-size: 13px; }
.copy-address svg { color: #7c909f; flex: none; }
.copy-address:hover, .copy-address:hover svg, .more-addresses:hover { color: var(--accent-strong); }
.copy-address:hover code { text-decoration: underline; }
.asset-register .copy-address.matched code {
  color: var(--accent-strong); background: #def4ed; white-space: normal; overflow-wrap: anywhere;
}
.asset-register .more-addresses { flex: none; white-space: nowrap; padding: 4px; font-size: 11px; font-weight: 600; color: #536878; background: #f0f4f6; }
.asset-register .more-addresses:hover { color: var(--accent-strong); background: #dcece8; }
.register-config { width: 14%; }
.register-amount { width: 13%; text-align: right; }
.register-amount strong { color: #183746; font-weight: 650; }
.register-amount b { font-weight: inherit; white-space: nowrap; }
.register-amount .amount-type { display: none; }
.register-amount strong span { color: var(--muted); font-size: 11px; font-weight: 450; }
.need-price { color: #975516; }
.asset-register .register-deadline { width: 15%; padding-left: clamp(15px, 2.1vw, 36px); }
.register-date time { color: #263e4b; font-weight: 550; }
.asset-register .register-date small { font-size: 11px; }
.asset-register .late time, .asset-register .late small { color: #ad382b; }
.asset-register .soon small { color: #94560a; }
.register-action { width: 112px; text-align: center; }
.asset-register .quick-pay {
  gap: 5px; justify-content: center; width: 100%; min-height: 32px; white-space: nowrap;
  font-weight: 550; color: var(--accent-strong); font-size: 12px;
}
.asset-register .quick-pay:hover, .asset-register tr:hover .quick-pay { background: var(--accent-soft); }
.asset-register .more-link { color: var(--muted); font-size: 12px; padding: 7px 2px; white-space: nowrap; }
.asset-register .more-link:hover { color: var(--accent-strong); text-decoration: underline; }
.muted { color: #6a7a89; font-size: 12px; }
@container inventory (max-width: 1040px) {
  .asset-register th, .asset-register td { padding-inline: 8px; }
  .asset-register .register-deadline { padding-left: 16px; }
  .register-action { width: 66px; }
  .register-amount .long-amount b { font-size: 12px; letter-spacing: -0.25px; }
  .quick-pay span { display: none; }
  .asset-register .quick-pay { background: #f1f8f6; }
  .quick-pay svg { width: 17px; height: 17px; }
  .node-icon { width: 30px; height: 30px; }
  .identity { gap: 8px; }
}
@container inventory (max-width: 875px) {
  .register-provider, .asset-register td .purpose { display: none; }
  .asset-register td .location { display: block; }
  .register-address { width: 23%; }
  .register-amount { width: 16%; }
  .asset-register .register-deadline { width: 18%; }
  .register-config { width: 110px; }
  .register-action { width: 60px; }
  .node-icon { display: none; }
}
@container inventory (max-width: 720px) {
  .register-config { display: none; }
  .register-amount .long-amount b { font-size: 11px; letter-spacing: -0.45px; }
  .register-address { width: 26%; }
  .register-amount { width: 18%; }
  .asset-register .register-deadline { width: 21%; }
}
@container inventory (max-width: 620px) {
  .asset-register, .asset-register tbody { display: block; }
  .asset-register thead { display: none; }
  .asset-register tr {
    display: grid;
    grid-template-columns: minmax(0,1fr) auto;
    align-items: center;
    gap: 3px 12px;
    padding: 12px 14px;
    border-top: 1px solid #e7edee;
  }
  .asset-register td, .asset-register tr > :first-child, .asset-register tr > :last-child,
  .asset-register .register-deadline {
    min-width: 0; width: auto; padding: 0; border: none; font-size: 12px;
  }
  .node-icon { display: grid; }
  .asset-register .identity-text small { font-size: 11px; }
  .register-name { grid-area: 1 / 1; }
  .register-action { grid-area: 1 / 2; justify-self: end; }
  .asset-register .quick-pay { padding: 7px 10px; min-height: 38px; }
  .quick-pay span { display: inline; }
  .register-address { grid-area: 2 / 1; }
  .register-ip .copy-address { min-height: 36px; }
  .asset-register .more-addresses { min-width: 30px; min-height: 30px; }
  .copy-address code { font-size: 12px; }
  .register-amount { grid-area: 2 / 2; max-width: 134px; }
  .register-amount strong { font-size: 13px; }
  .asset-register .register-amount small { display: none; }
  .register-amount .amount-type { display: inline; margin-right: 2px; }
  .register-deadline { grid-area: 3 / 1 / auto / -1; }
  .register-date { display: flex; align-items: baseline; gap: 10px; }
  .asset-register .register-date small { margin: 0; font-size: 12px; }
}
@container inventory (max-width: 355px) {
  .asset-register tr { gap: 3px 8px; padding-inline: 11px; }
  .node-icon { display: none; }
  .asset-register .quick-pay { padding: 7px 8px; font-size: 11px; }
  .register-amount { max-width: 108px; }
  .asset-register .register-amount strong { font-size: 12px; }
}
</style>
