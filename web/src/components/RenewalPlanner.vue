<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { ArrowUpRight, CalendarDays, ChevronLeft, ChevronRight } from "@lucide/vue";
import { eventNames, money, today } from "../format";
import type { RenewalEvent } from "../models";
import {
  eventsInMonth, firstMonth, lastMonth, monthLabel, paymentPlan, shiftMonth,
} from "../renewalSchedule";
import RenewalMonthGrid from "./RenewalMonthGrid.vue";
import TablePager from "./TablePager.vue";

const props = defineProps<{
  month: string;
  events: RenewalEvent[];
  periods: ReadonlyMap<string, string>;
  timezone: string;
}>();
const emit = defineEmits<{ month: [value: string]; open: [id: string]; pay: [id: string] }>();
const currentDate = computed(() => today(props.timezone));
const currentMonth = computed(() => currentDate.value.slice(0, 7));
const months = computed(() => [...new Set([
  currentMonth.value, props.month, ...props.events.map((e) => e.due_on.slice(0, 7)),
])].sort());
const dates = computed(() => eventsInMonth(props.events, props.month));
const plan = computed(() => paymentPlan(dates.value, props.periods));
const selected = ref("");
const agendaHeading = ref<HTMLElement>();
const page = ref(1);
const agenda = computed(() => selected.value
  ? plan.value.entries.filter(({ event }) => event.due_on === selected.value)
  : plan.value.entries);
const visible = computed(() => agenda.value.slice((page.value - 1) * 10, page.value * 10));
watch(dates, (events) => {
  if (!events.some((event) => event.due_on === selected.value)) selected.value = "";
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
      <RenewalMonthGrid v-model="selected" :events="dates" :month="month" :today="currentDate" />
      <footer class="calendar-note">
        <span>点选有标记的日期查看当天事项。</span>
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
      </section>

      <section class="panel agenda">
        <header ref="agendaHeading" class="panel-header">
          <h3 aria-live="polite">
            {{ selected ? Number(selected.slice(5, 7)) + ' 月 ' + Number(selected.slice(8)) + ' 日' : '全月事项' }}
            <span class="count">{{ agenda.length }} 项</span>
          </h3>
          <button v-if="selected" class="text-button" @click="selected = ''">查看全月</button>
        </header>
        <div v-for="{ event, charge } in visible" :key="event.server_id + event.kind" class="agenda-entry">
          <div class="when">
            <time :datetime="event.due_on" :class="{ overdue: event.days < 0 }">{{ event.due_on.slice(5) }}</time>
            <small :class="event.kind">{{ eventNames[event.kind] }}</small>
          </div>
          <div class="entry-info">
            <button class="entry-name" @click="emit('open', event.server_id)">{{ event.name }}</button>
            <div class="entry-cost">
              <span v-if="charge === 'expiry'">仅到期提醒</span>
              <span v-else-if="charge === 'free'">免费</span>
              <span v-else-if="charge === 'usage'">按量计费</span>
              <span v-else-if="charge === 'missing'">金额待补</span>
              <span v-else>{{ money(event.amount_minor, event.currency) }} {{ event.currency }}</span>
              <span v-if="event.auto_renew && charge !== 'expiry' && charge !== 'free'" class="auto">自动续费 · 待核对</span>
              <span v-if="event.days < 0" class="overdue">已逾期</span>
            </div>
          </div>
          <button v-if="charge === 'free' || charge === 'expiry'" class="text-button"
            @click="emit('open', event.server_id)">查看详情<ArrowUpRight :size="13" /></button>
          <button v-else class="button secondary" @click="emit('pay', event.server_id)">
            登记付款<ArrowUpRight :size="13" />
          </button>
        </div>
        <div v-if="!agenda.length" class="empty compact">
          <CalendarDays :size="25" />
          <h3>这个月没有已设日期</h3>
          <p>月历只显示在用服务器已填写的付款日和到期日。</p>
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
.plan-column { display: grid; gap: 14px; min-width: 0; grid-template-columns: minmax(0, 1fr); }
.total-panel { padding: 16px 18px; }
.amounts { display: flex; flex-wrap: wrap; gap: 6px 24px; margin-top: 10px; color: var(--accent-strong); font-size: 21px; }
.amounts small { font-weight: 500; color: #536774; }
.total-panel p { margin-top: 7px; font-size: 12px; color: var(--muted); line-height: 1.65; }
.total-panel .excluded { display: flex; flex-wrap: wrap; gap: 4px 10px; color: #865621; }
.agenda-entry {
  display: grid; grid-template-columns: auto minmax(0,1fr) auto; align-items: center;
  gap: 16px; border-top: 1px solid #e8efef; padding: 14px 16px;
}
.when { display: grid; gap: 4px; justify-items: center; font-weight: 550; color: #485f70; font-size: 13px; }
.when small { background: var(--accent-soft); color: var(--accent-strong); font-size: 11px; padding: 2px 7px; border-radius: 4px; }
.when .payment { background: #eaf1fb; color: #325f99; }
.when .expiry { background: #fbf3e5; color: #8d571b; }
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
