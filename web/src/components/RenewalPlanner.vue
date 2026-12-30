<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { ArrowUpRight, CalendarDays, ChevronLeft, ChevronRight } from "@lucide/vue";
import { eventNames, money, today } from "../format";
import type { Payment, RenewalEvent } from "../models";
import { paymentsInPeriod, paymentTotals } from "../paymentPresentation";
import {
  eventsInMonth, firstMonth, lastMonth, monthlyAgenda, monthLabel, paymentPlan, shiftMonth,
} from "../renewalSchedule";
import RenewalMonthGrid from "./RenewalMonthGrid.vue";
import TablePager from "./TablePager.vue";

const props = defineProps<{
  month: string;
  events: RenewalEvent[];
  payments: Payment[];
  periods: ReadonlyMap<string, string>;
  locations: ReadonlyMap<string, string>;
  timezone: string;
}>();
const emit = defineEmits<{ month: [value: string]; open: [id: string]; pay: [id: string] }>();
const currentDate = computed(() => today(props.timezone));
const currentMonth = computed(() => currentDate.value.slice(0, 7));
const scheduled = computed(() => [...new Set(props.events.map((e) => e.due_on.slice(0, 7)))].sort());
const nextScheduled = computed(() => scheduled.value.find((m) => m > props.month));
const months = computed(() => [...new Set([
  currentMonth.value, props.month, ...scheduled.value, ...props.payments.map((p) => p.paid_on.slice(0, 7)),
])].sort());
const dates = computed(() => eventsInMonth(props.events, props.month));
const plan = computed(() => paymentPlan(dates.value, props.periods));
const receipts = computed(() => paymentsInPeriod(props.payments, props.month));
const paid = computed(() => paymentTotals(receipts.value));
const showPaid = ref(true);
const items = computed(() => monthlyAgenda(plan.value, showPaid.value ? receipts.value : []));
const selected = ref("");
const agendaHeading = ref<HTMLElement>();
const page = ref(1);
const agenda = computed(() => selected.value
  ? items.value.filter((item) => item.date === selected.value)
  : items.value);
const visible = computed(() => agenda.value.slice((page.value - 1) * 10, page.value * 10));
watch(items, (next) => {
  if (!next.some((item) => item.date === selected.value)) selected.value = "";
});
watch(agenda, () => { page.value = 1; });
watch(selected, (date) => {
  if (date) agendaHeading.value?.scrollIntoView({ block: "nearest" });
}, { flush: "post" });
</script>

<template>
  <div class="planner">
    <section class="panel calendar-panel">
      <header class="panel-header month-heading">
        <div class="month-choice">
          <CalendarDays :size="18" aria-hidden="true" />
          <select aria-label="选择月份" :value="month"
            @change="emit('month', ($event.target as HTMLSelectElement).value)">
            <option v-for="value in months" :key="value" :value="value">{{ monthLabel(value) }}</option>
          </select>
        </div>
        <div class="month-buttons">
          <button class="icon-button" aria-label="上个月" :disabled="month === firstMonth"
            @click="emit('month', shiftMonth(month, -1))"><ChevronLeft :size="17" /></button>
          <button class="button secondary" :disabled="month === currentMonth" @click="emit('month', currentMonth)">本月</button>
          <button class="icon-button" aria-label="下个月" :disabled="month === lastMonth"
            @click="emit('month', shiftMonth(month, 1))"><ChevronRight :size="17" /></button>
        </div>
      </header>
      <RenewalMonthGrid v-model="selected" :items="items" :month="month" :today="currentDate" />
      <footer class="calendar-note">
        <label v-if="receipts.length"><input v-model="showPaid" type="checkbox" />显示实付记录</label>
        <span v-else>点选有标记的日期查看当天事项。</span>
        <span>{{ timezone }}</span>
      </footer>
    </section>

    <div class="plan-column" :class="{ 'day-active': selected }">
      <section class="panel total-panel" aria-live="polite">
        <h3>全月计划付款<span class="count">{{ plan.counts.fixed }} 笔</span></h3>
        <div v-if="plan.totals.length" class="amounts">
          <strong v-for="[currency, amount] in plan.totals" :key="currency">
            {{ money(amount, currency) }} <small>{{ currency }}</small>
          </strong>
        </div>
        <p>仅汇总已知的固定费用，到期提醒不另计费。</p>
        <p v-if="plan.counts.missing || plan.counts.usage || plan.counts.free" class="excluded">
          未计入
          <span v-if="plan.counts.missing">金额待补 {{ plan.counts.missing }} 项</span>
          <span v-if="plan.counts.usage">按量计费 {{ plan.counts.usage }} 项</span>
          <span v-if="plan.counts.free">免费 {{ plan.counts.free }} 项</span>
        </p>
        <div class="paid-summary">
          <h3>全月实付<span class="count">{{ receipts.length }} 笔</span></h3>
          <a v-if="receipts.length" :href="'#billing/' + month" class="text-button">查看付款明细<ArrowUpRight :size="13" /></a>
          <div v-if="paid.length" class="paid-totals">
            <strong v-for="[currency, amount] in paid" :key="currency">
              {{ money(amount, currency) }} <small>{{ currency }}</small>
            </strong>
          </div>
          <span v-else>暂无实付记录</span>
        </div>
      </section>

      <section class="panel agenda">
        <header ref="agendaHeading" class="panel-header">
          <h3 aria-live="polite">
            {{ selected ? Number(selected.slice(5, 7)) + ' 月 ' + Number(selected.slice(8)) + ' 日' : '全月事项' }}
            <span class="count">{{ agenda.length }} 项</span>
          </h3>
          <button v-if="selected" class="text-button" @click="selected = ''">查看全月</button>
        </header>
        <div v-for="item in visible" :key="item.key" class="agenda-entry">
          <div class="when">
            <time :datetime="item.date" :class="{ overdue: item.overdue }">{{ item.date.slice(5) }}</time>
            <small :class="item.kind">{{ eventNames[item.kind] }}</small>
          </div>
          <div class="entry-info">
            <div class="entry-heading">
              <button class="entry-name" @click="emit('open', item.source.server_id)">{{ item.name }}</button>
              <span v-if="locations.get(item.source.server_id)">{{ locations.get(item.source.server_id) }}</span>
            </div>
            <div class="entry-cost">
              <span v-if="item.charge === 'expiry'">仅到期提醒</span>
              <span v-else-if="item.charge === 'free'">免费</span>
              <span v-else-if="item.charge === 'usage'">按量计费</span>
              <span v-else-if="item.charge === 'missing'">金额待补</span>
              <span v-else>{{ money(item.source.amount_minor, item.source.currency) }} {{ item.source.currency }}</span>
              <span v-if="item.canPay && item.autoRenew" class="auto">自动续费 · 待核对</span>
              <span v-if="item.overdue" class="overdue">已逾期</span>
            </div>
          </div>
          <button v-if="!item.canPay" class="text-button"
            @click="emit('open', item.source.server_id)">查看详情<ArrowUpRight :size="13" /></button>
          <button v-else class="button secondary" @click="emit('pay', item.source.server_id)">
            登记付款<ArrowUpRight :size="13" />
          </button>
        </div>
        <div v-if="!agenda.length" class="empty compact">
          <CalendarDays :size="25" />
          <h3>这个月没有已设提醒</h3>
          <p>在用服务器的付款日和到期日会显示在这里。</p>
          <button v-if="nextScheduled" class="text-button next-scheduled" @click="emit('month', nextScheduled)">
            下一次安排 · {{ monthLabel(nextScheduled) }}<ChevronRight :size="14" />
          </button>
        </div>
        <TablePager v-if="agenda.length > 10" v-model:page="page" :total="agenda.length" />
      </section>
    </div>
  </div>
</template>

<style scoped>
.planner {
  display: grid;
  grid-template-columns: minmax(0, 1.1fr) minmax(0, 1fr);
  align-items: start;
  gap: 16px;
  font-variant-numeric: tabular-nums;
}
.month-heading { gap: 8px; }
.month-choice, .month-buttons, .total-panel h3 { display: flex; align-items: center; gap: 8px; }
.month-choice { color: var(--accent-strong); }
.month-choice select {
  color: #20373e;
  background: white;
  border: 0;
  border-radius: 5px;
  font-size: 16px;
  font-weight: 600;
  padding: 5px 2px;
  cursor: pointer;
}
.month-buttons .icon-button { color: #475d6d; width: 34px; height: 34px; }
.calendar-note {
  display: flex; justify-content: space-between; flex-wrap: wrap; gap: 4px 12px;
  border-top: 1px solid var(--line); padding: 12px 16px;
  font-size: 12px; color: var(--muted); line-height: 1.6;
}
.calendar-note label { display: inline-flex; gap: 6px; align-items: center; cursor: pointer; }
.calendar-note input { margin: 0; }
.plan-column { display: grid; gap: 14px; min-width: 0; grid-template-columns: minmax(0, 1fr); }
.total-panel { padding: 16px 18px; }
.amounts { display: flex; flex-wrap: wrap; gap: 6px 24px; margin-top: 10px; color: var(--accent-strong); font-size: 21px; }
.amounts small { font-weight: 500; color: #536774; }
.total-panel p { margin-top: 7px; font-size: 12px; color: var(--muted); line-height: 1.65; }
.total-panel .excluded { display: flex; flex-wrap: wrap; gap: 4px 10px; color: #865621; }
.paid-summary {
  display: flex; flex-wrap: wrap; gap: 8px 12px; align-items: center; justify-content: space-between;
  margin-top: 13px; padding-top: 13px; border-top: 1px solid var(--line);
}
.paid-summary > span { color: var(--muted); font-size: 12px; }
.paid-summary a, .next-scheduled { color: var(--accent-strong); }
.paid-totals { display: flex; flex-wrap: wrap; flex-basis: 100%; gap: 4px 20px; color: #34495a; font-size: 16px; }
.paid-totals small { color: var(--muted); font-weight: 400; }
.next-scheduled { margin-top: 12px; }
.agenda-entry {
  display: grid; grid-template-columns: auto minmax(0,1fr) auto; align-items: center;
  gap: 16px; border-top: 1px solid #e8efef; padding: 14px 16px;
}
.when { display: grid; gap: 4px; justify-items: center; font-weight: 550; color: #485f70; font-size: 13px; }
.when small { background: var(--accent-soft); color: var(--accent-strong); font-size: 11px; padding: 2px 7px; border-radius: 4px; }
.when .payment { background: #eaf1fb; color: #325f99; }
.when .expiry { background: #fbf3e5; color: #8d571b; }
.when .paid { background: #f1edfc; color: #63469a; }
.entry-heading { display: flex; align-items: baseline; flex-wrap: wrap; gap: 3px 10px; }
.entry-heading span { font-size: 11px; color: var(--muted); overflow-wrap: anywhere; }
.entry-name { border: 0; background: none; padding: 0; text-align: left; color: #193b41; font-weight: 600; overflow-wrap: anywhere; }
.entry-name:hover { text-decoration: underline; }
.entry-cost { display: flex; flex-wrap: wrap; gap: 4px 10px; margin-top: 5px; font-size: 12px; color: var(--muted); }
.auto { color: var(--accent-strong); }
.overdue { color: #ac4238; }
@media (max-width: 900px) {
  .planner { grid-template-columns: minmax(0, 1fr); gap: 12px; }
  .plan-column { gap: 12px; }
  .day-active .agenda { grid-row: 1; }
  .agenda .panel-header { scroll-margin-bottom: 96px; }
}
@media (max-width: 700px) {
  .month-heading { padding: 10px; }
  .month-buttons, .month-choice { gap: 2px; }
  .month-choice select { font-size: 14px; }
  .month-buttons .button { padding: 6px 10px; }
  .calendar-note { padding: 9px 12px; font-size: 11px; }
  .total-panel, .agenda-entry { padding: 12px; }
  .amounts { font-size: 18px; gap: 4px 14px; }
  .agenda-entry { gap: 10px; }
  .agenda-entry .button { padding: 6px 8px; gap: 4px; }
}
</style>
