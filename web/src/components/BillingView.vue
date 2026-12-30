<script setup lang="ts">
import { computed, onDeactivated, ref, watch } from "vue";
import {
  ArrowUpRight,
  ChevronRight,
  Plus,
  Search,
  Wallet,
  X,
} from "@lucide/vue";
import { money, periods, today } from "../format";
import type { Payment, Server } from "../models";
import { matchesServerQuery } from "../serverList";
import Modal from "./Modal.vue";
import PaymentDates from "./PaymentDates.vue";
import TablePager from "./TablePager.vue";

const props = defineProps<{
  servers: Server[];
  payments: Payment[];
  timezone: string;
}>();
const emit = defineEmits<{ open: [id: string]; pay: [id: string] }>();
const query = ref("");
const year = ref("");
const currency = ref("");
const page = ref(1);
const pickerOpen = ref(false);
const pickerQuery = ref("");
onDeactivated(() => { pickerOpen.value = false; });
const years = computed(() =>
  [
    ...new Set([
      today(props.timezone).slice(0, 4),
      ...props.payments.map((p) => p.paid_on.slice(0, 4)),
    ]),
  ]
    .sort()
    .reverse(),
);
const currencies = computed(() =>
  [...new Set(props.payments.map((p) => p.currency))].sort(),
);
const filtered = computed(() =>
  props.payments
    .filter(
      (p) =>
        (!year.value || p.paid_on.startsWith(year.value)) &&
        (!currency.value || p.currency === currency.value) &&
        (!query.value.trim() ||
          `${p.server_name} ${p.note}`
            .toLowerCase()
            .includes(query.value.trim().toLowerCase())),
    )
    .sort(
      (a, b) =>
        b.paid_on.localeCompare(a.paid_on) || b.created_at - a.created_at,
    ),
);
const visible = computed(() =>
  filtered.value.slice((page.value - 1) * 10, page.value * 10),
);
const totals = computed(() => {
  const result: Record<string, number> = {};
  for (const payment of filtered.value)
    result[payment.currency] =
      (result[payment.currency] || 0) + payment.amount_minor;
  return Object.entries(result).sort(([a], [b]) => a.localeCompare(b));
});
const activeServers = computed(() => props.servers.filter((server) => server.status === "active"));
const filteredServers = computed(() =>
  activeServers.value.filter((server) => matchesServerQuery(server, pickerQuery.value)),
);
const hasFilters = computed(
  () => !!(query.value || year.value || currency.value),
);
watch(
  [query, year, currency, () => props.payments.length],
  () => (page.value = 1),
);
function reset() {
  query.value = "";
  year.value = "";
  currency.value = "";
}
function pickServer(id: string) {
  pickerOpen.value = false;
  emit("pay", id);
}
function openPicker() {
  pickerQuery.value = "";
  pickerOpen.value = true;
}
</script>

<template>
  <section class="panel billing-panel">
    <header class="panel-header">
      <div>
        <h3>
          付款记录<span class="count">{{ filtered.length }}</span>
        </h3>
        <p>记录已经支付的费用</p>
      </div>
      <button v-if="payments.length && activeServers.length" class="button primary" @click="openPicker">
        <Plus :size="16" />登记付款
      </button>
    </header>
    <div v-if="payments.length" class="table-toolbar billing-toolbar">
      <label class="search-box"
        ><Search :size="17" /><input
          v-model="query"
          aria-label="搜索付款记录"
          placeholder="搜索服务器或付款备注…" /><button
          v-if="query"
          class="icon-button"
          aria-label="清除付款搜索"
          @click="query = ''"
        >
          <X :size="14" /></button
      ></label>
      <div class="table-filters">
        <select v-model="year" aria-label="付款年份">
          <option value="">全部年份</option>
          <option v-for="value in years" :key="value" :value="value">
            {{ value }} 年
          </option></select
        ><select v-model="currency" aria-label="付款币种">
          <option value="">全部币种</option>
          <option v-for="value in currencies" :key="value" :value="value">
            {{ value }}
          </option></select
        ><button v-if="hasFilters" class="text-button" @click="reset">
          重置
        </button>
      </div>
    </div>
    <div v-if="filtered.length" class="table-wrap">
      <table class="payment-table">
        <thead>
          <tr>
            <th>服务器 / 备注</th>
            <th>付款日期</th>
            <th class="payment-amount">实际金额</th>
            <th title="登记这笔付款时保存的下次付款日与实际到期日">登记后日期</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="payment in visible" :key="payment.id">
            <td>
              <button
                class="payment-server-link"
                @click="emit('open', payment.server_id)"
              >
                <span>{{ payment.server_name }}</span
                ><ArrowUpRight :size="13" /></button
              ><span class="cell-sub payment-note" :title="payment.note">{{
                payment.note || "服务器付款"
              }}</span>
            </td>
            <td class="payment-date">
              <span class="mobile-field-label">付款日期</span
              >{{ payment.paid_on }}
            </td>
            <td class="payment-amount">
              <strong>{{
                money(payment.amount_minor, payment.currency)
              }}</strong
              ><small>{{ payment.currency }}</small>
            </td>
            <td class="payment-renewal-date">
              <span class="mobile-field-label">登记后日期</span>
              <PaymentDates :payment="payment" />
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else-if="hasFilters" class="empty compact">
      <Search :size="26" />
      <h3>没有找到匹配的付款</h3>
      <p>试试其他关键词、年份或币种。</p>
      <button class="button secondary" @click="reset">清除筛选</button>
    </div>
    <div v-else class="empty">
      <span class="empty-icon"><Wallet :size="30" /></span>
      <h3>{{ activeServers.length ? '记下第一笔付款' : '暂无付款记录' }}</h3>
      <p>{{ activeServers.length ? '选择一台服务器，登记金额并更新续费日期。' : '添加服务器后，可以在这里登记付款。' }}</p>
      <button v-if="activeServers.length" class="button primary" @click="openPicker">
        <Plus :size="16" />登记付款
      </button>
      <a v-else href="#assets" class="button secondary">前往资产管理</a>
    </div>
    <TablePager
      v-if="filtered.length"
      v-model:page="page"
      :total="filtered.length"
      ><span>共 {{ filtered.length }} 笔</span>
      <div class="payment-totals">
        <span v-for="[code, amount] in totals" :key="code"
          >{{ money(amount, code) }} <small>{{ code }}</small></span
        >
      </div></TablePager
    >
  </section>
  <Modal
    v-if="pickerOpen"
    title="选择付款的服务器"
    subtitle="选择后填写实际金额和新的付款日期"
    @close="pickerOpen = false"
    ><div class="payment-picker">
      <label class="search-box"
        ><Search :size="16" /><input
          v-model="pickerQuery"
          aria-label="查找付款服务器"
          placeholder="搜索名称、IP、地区或标签…"
          autofocus
      /><button v-if="pickerQuery" class="icon-button" aria-label="清除服务器搜索" @click="pickerQuery = ''"><X :size="14" /></button></label>
      <div class="server-picker-list">
        <button
          v-for="server in filteredServers"
          :key="server.id"
          class="server-picker-option"
          @click="pickServer(server.id)"
        >
          <span class="provider-avatar">{{
            (server.provider || server.name).slice(0, 1).toUpperCase()
          }}</span
          ><span class="picker-server-name"
            ><strong>{{ server.name }}</strong
            ><small>{{
              [server.provider, server.region, server.ssh_host].filter(Boolean).join(" · ")
            }}</small></span
          ><span class="picker-server-cost"
            ><template v-if="server.billing.period === 'free'">免费</template
            ><template v-else-if="server.billing.amount_minor">{{ money(server.billing.amount_minor, server.billing.currency) }}</template
            ><template v-else>费用待补充</template
            ><small v-if="server.billing.period !== 'free'">{{ server.billing.currency }} · {{ periods[server.billing.period].label }}</small></span
          ><ChevronRight :size="16" />
        </button>
      </div>
      <div v-if="!filteredServers.length" class="empty compact">
        <p>{{ pickerQuery.trim() ? "没有匹配的服务器" : "还没有使用中的服务器" }}</p>
        <button v-if="pickerQuery.trim()" class="button secondary" @click="pickerQuery = ''">查看全部服务器</button>
        <a
          v-else
          class="button secondary"
          href="#assets"
          @click="pickerOpen = false"
          >前往添加服务器</a
        >
      </div>
    </div></Modal
  >
</template>

<style scoped>
.payment-table td {
  font-size: 13px;
  font-variant-numeric: tabular-nums;
}
.payment-table .payment-amount { text-align: right; }
.billing-toolbar .search-box {
  max-width: 360px;
}
.payment-server-link {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  max-width: 100%;
  padding: 0;
  border: 0;
  background: transparent;
  color: #4a586e;
  font-size: 13px;
  font-weight: 550;
  text-align: left;
}
.payment-server-link svg {
  color: #a4afbe;
  flex: none;
}
.payment-server-link > span {
  min-width: 0;
  overflow-wrap: anywhere;
}
.payment-server-link:hover {
  color: #426796;
}
.payment-note {
  max-width: 290px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.payment-amount strong {
  font-size: 13px;
  color: #48576c;
}
.payment-amount > small {
  font-size: 10px;
  color: #8995a8;
  margin-left: 6px;
}
.mobile-field-label {
  display: none;
}
.payment-totals {
  display: flex;
  flex-wrap: wrap;
  gap: 5px 16px;
  font-size: 12px;
  color: #5a687c;
}
.payment-totals small {
  color: #8c98aa;
  font-size: 10px;
}
.payment-picker {
  padding: 18px;
}
.payment-picker .search-box {
  max-width: none;
  margin-bottom: 14px;
}
.server-picker-list {
  max-height: 360px;
  overflow-y: auto;
}
.server-picker-option {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 11px;
  padding: 11px 2px;
  border: 0;
  border-bottom: 1px solid #edf0f4;
  background: transparent;
  text-align: left;
}
.server-picker-option:hover {
  background: #f5f8fc;
}
.picker-server-name {
  flex: 1;
  min-width: 0;
}
.picker-server-name strong {
  display: block;
  color: #536177;
  font-size: 12px;
  overflow-wrap: anywhere;
}
.picker-server-name small {
  display: block;
  color: #8995a7;
  font-size: 10px;
  margin-top: 5px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}
.picker-server-cost {
  white-space: nowrap;
  font-size: 12px;
  color: #69768a;
}
.picker-server-cost small {
  display: block;
  font-size: 10px;
  color: #8b97a8;
  margin-top: 5px;
  text-align: right;
}
.server-picker-option > svg {
  color: #a7b0be;
  flex: none;
}
@media (max-width: 700px) {
  .billing-toolbar .search-box {
    max-width: none;
  }
  .billing-toolbar .text-button {
    flex: none;
    padding: 8px 3px;
  }
  .payment-table,
  .payment-table tbody {
    display: block;
    width: 100%;
    white-space: normal;
  }
  .payment-table thead {
    display: none;
  }
  .payment-table tbody {
    padding: 0 16px;
  }
  .payment-table tr {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 10px;
    padding: 14px 0;
    border-bottom: 1px solid #edf0f4;
  }
  .payment-table tr:last-child {
    border-bottom: 0;
  }
  .payment-table td {
    border: 0;
    padding: 0;
  }
  .payment-table td:first-child {
    grid-column: 1;
    grid-row: 1;
    min-width: 0;
  }
  .payment-table .payment-amount {
    grid-column: 2;
    grid-row: 1;
    text-align: right;
  }
  .payment-table .payment-amount small {
    display: block;
    margin: 5px 0 0;
  }
  .payment-table .payment-date {
    grid-column: 1;
    grid-row: 2;
    font-size: 11px;
  }
  .payment-table .payment-renewal-date {
    grid-column: 2;
    grid-row: 2;
    font-size: 11px;
    text-align: right;
  }
  .mobile-field-label {
    display: block;
    color: #939eae;
    font-size: 10px;
    margin-bottom: 5px;
  }
  .payment-note {
    max-width: 100%;
    white-space: normal;
    overflow-wrap: anywhere;
    line-height: 1.6;
  }
  .payment-picker {
    padding: 18px;
  }
}
</style>
