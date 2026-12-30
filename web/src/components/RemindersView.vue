<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { ArrowUpRight, BellRing, ShieldCheck } from "@lucide/vue";
import type { Delivery, Payment, RenewalEvent, Server } from "../models";
import { eventNames, money, providerRegion, remaining, timestamp, today } from "../format";
import { filterRenewalTasks, latestPayments, renewalTasks, type ReminderFilter } from "../reminderPresentation";
import RenewalPlanner from "./RenewalPlanner.vue";
import SectionTabs from "./SectionTabs.vue";
import TablePager from "./TablePager.vue";

const props = defineProps<{
  month: string;
  events: RenewalEvent[];
  payments: Payment[];
  demo: boolean;
  deliveries: Delivery[];
  servers: Server[];
  timezone: string;
}>();
const emit = defineEmits<{ month: [value: string]; open: [id: string]; pay: [id: string] }>();
const sections = [{ id: "tasks", label: "近期待办" }, { id: "calendar", label: "续费月历" }];
function switchSection(section: string) {
  emit("month", section === "calendar" ? props.month || today(props.timezone).slice(0, 7) : "");
}
const filter = ref<ReminderFilter>("all");
const periods = computed(() => new Map(props.servers.map((server) => [server.id, server.billing.period])));
const locations = computed(() => new Map(props.servers.map((s) => [s.id, providerRegion(s)])));
const tasks = computed(() => renewalTasks(props.events));
const lastPaid = computed(() => latestPayments(props.payments));
const visible = computed(() => filterRenewalTasks(tasks.value, filter.value).map((task) => ({
  ...task, period: periods.value.get(task.serverId), payment: lastPaid.value.get(task.serverId),
})));
const filters = computed(() => [
  { id: "all" as const, label: "全部", count: tasks.value.length },
  { id: "overdue" as const, label: "已逾期", count: filterRenewalTasks(tasks.value, "overdue").length },
  { id: "week" as const, label: "7 天内", count: filterRenewalTasks(tasks.value, "week").length },
]);
const historyPage = ref(1);
const history = computed(() => props.deliveries.slice((historyPage.value - 1) * 10, historyPage.value * 10));
watch(() => props.deliveries, () => { historyPage.value = 1; });
const deliveryLabels: Record<string, string> = {
  sent: "已发送", failed: "发送失败", pending: "待发送",
};
</script>

<template>
  <SectionTabs label="续费视图" :items="sections" :model-value="month ? 'calendar' : 'tasks'"
    @update:model-value="switchSection">
    <RenewalPlanner v-if="month" :month="month" :events="events" :payments="payments" :periods="periods"
      :locations="locations" :timezone="timezone"
      @month="emit('month', $event)" @open="emit('open', $event)" @pay="emit('pay', $event)" />
    <section v-else class="panel reminder-panel">
      <header class="panel-header reminder-heading">
        <div><h3>待核对服务器<span class="count">{{ tasks.length }} 台</span></h3>
          <p>未来 30 天及尚未处理的逾期日期</p></div>
        <div class="reminder-filters" aria-label="筛选续费待办">
          <button v-for="item in filters" :key="item.id" :class="{ active: filter === item.id }"
            :aria-pressed="filter === item.id" @click="filter = item.id">
            {{ item.label }}<small>{{ item.count }}</small>
          </button>
        </div>
      </header>
      <div v-for="task in visible" :key="task.serverId" class="reminder-task">
        <div class="task-information">
          <div class="task-title">
            <button @click="emit('open', task.serverId)">{{ task.name }}</button>
            <span v-if="locations.get(task.serverId)" class="task-location">{{ locations.get(task.serverId) }}</span>
            <span :class="['deadline-state', { overdue: task.focus.days < 0, soon: task.focus.days >= 0 && task.focus.days <= 7 }]">
              {{ remaining(task.focus.days) }}
            </span>
          </div>
          <div class="task-deadlines">
            <span v-for="deadline in task.deadlines" :key="deadline.kind" :class="{ overdue: deadline.days < 0 }">
              {{ eventNames[deadline.kind] }} <time :datetime="deadline.due_on">{{ deadline.due_on }}</time>
            </span>
            <span v-if="task.focus.auto_renew" class="auto-renew">自动续费 · 待核对扣款</span>
          </div>
        </div>
        <p v-if="task.payment" class="last-payment">
          <span>上次实付 <time :datetime="task.payment.paid_on">{{ task.payment.paid_on }}</time></span>
          <strong>{{ money(task.payment.amount_minor, task.payment.currency) }} {{ task.payment.currency }}</strong>
        </p>
        <p v-else class="last-payment">{{ task.period === 'free' ? "免费资产" : "尚无付款记录" }}</p>
        <div class="task-cost">
          <small>{{ task.period === 'usage' ? "按量月预算" : "账期费用" }}</small>
          <strong v-if="task.period === 'free'">免费</strong>
          <strong v-else-if="task.focus.amount_minor">
            {{ money(task.focus.amount_minor, task.focus.currency) }}
            <small>{{ task.focus.currency }}</small>
          </strong>
          <span v-else class="missing-cost">待补充</span>
        </div>
        <button v-if="task.period === 'free'" class="button secondary task-payment" @click="emit('open', task.serverId)">查看详情<ArrowUpRight :size="13" /></button>
        <button v-else class="button secondary task-payment" @click="emit('pay', task.serverId)">登记付款<ArrowUpRight :size="13" /></button>
      </div>
      <div v-if="!visible.length" class="empty compact">
        <ShieldCheck :size="26" />
        <h3>{{ tasks.length ? "这个分类下暂无待办" : "近期没有待处理日期" }}</h3>
        <button v-if="tasks.length" class="text-button" @click="filter = 'all'">查看全部待办</button>
        <p v-else>填写付款日或实际到期日后，会在这里提醒。</p>
      </div>
      <footer class="reminder-note"><BellRing :size="13" />日期按 {{ timezone }} 计算，自动续费仍需核实扣款结果。</footer>
    </section>
  </SectionTabs>

  <section v-if="!demo" class="panel notification-panel">
    <header class="panel-header">
      <div><h3>外部通知记录<span v-if="deliveries.length" class="count">{{ deliveries.length }}</span></h3>
        <p>发送结果与重试情况</p></div>
      <a href="#settings/notifications" class="text-button">通知设置<ArrowUpRight :size="14" /></a>
    </header>
    <div v-if="deliveries.length" class="table-wrap">
      <table class="notification-history">
        <thead><tr><th>服务器</th><th>日期 / 类型</th><th>状态</th><th>尝试次数</th><th>结果</th></tr></thead>
        <tbody>
          <tr v-for="delivery in history" :key="delivery.id">
            <td class="delivery-server">{{ delivery.name }}</td>
            <td class="delivery-date">{{ delivery.due_on }} · {{ eventNames[delivery.kind] }}</td>
            <td class="delivery-status"><span :class="['badge', delivery.status === 'sent' ? 'green' : delivery.status === 'failed' ? 'amber' : 'muted']">{{ deliveryLabels[delivery.status] }}</span></td>
            <td class="delivery-attempts">{{ delivery.attempts }} / 3 次</td>
            <td class="delivery-result">{{ delivery.last_error || (delivery.sent_at ? timestamp(delivery.sent_at, timezone) : '等待检查') }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else class="notification-empty">尚无外部通知记录，可在通知设置中配置接收端。</div>
    <TablePager v-if="deliveries.length" v-model:page="historyPage" :total="deliveries.length" />
  </section>
</template>

<style scoped>
.reminder-heading { flex-wrap: wrap; padding-bottom: 14px; }
.reminder-filters { display: flex; gap: 4px; }
.reminder-filters button {
  display: inline-flex; align-items: center; gap: 6px;
  background: none; border: 0; border-radius: 5px;
  padding: 7px 10px; font-size: 12px; color: #788599;
}
.reminder-filters button:hover { background: #f5f7fa; }
.reminder-filters button.active { background: var(--accent-soft); color: var(--accent-strong); }
.reminder-filters small { font-size: 11px; font-variant-numeric: tabular-nums; }
.reminder-task {
  display: grid; grid-template-columns: minmax(0, 1fr) minmax(155px, 20%) minmax(110px, 15%) auto;
  align-items: center; gap: 20px; padding: 20px 18px;
  border-top: 1px solid #edf0f4;
}
.task-information { min-width: 0; }
.task-title { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 12px; }
.task-title > button {
  padding: 0; border: 0; background: none; text-align: left;
  font-size: 14px; font-weight: 600; color: #193b41; overflow-wrap: anywhere;
}
.task-title > button:hover { text-decoration: underline; }
.task-location { color: var(--muted); font-size: 12px; overflow-wrap: anywhere; }
.deadline-state { font-size: 11px; color: #6b798d; white-space: nowrap; }
.overdue { color: #ac4238; }
.deadline-state.overdue { background: #fff0ed; padding: 3px 6px; border-radius: 4px; }
.deadline-state.soon { color: #9c682a; background: #fbf3e5; padding: 3px 6px; border-radius: 4px; }
.task-deadlines { display: flex; flex-wrap: wrap; gap: 6px 16px; margin-top: 8px; color: var(--muted); font-size: 12px; }
.task-deadlines time { font-variant-numeric: tabular-nums; margin-left: 3px; }
.task-deadlines .auto-renew { color: var(--accent-strong); }
.last-payment { font-size: 12px; color: var(--muted); font-variant-numeric: tabular-nums; }
.last-payment strong { display: block; font-size: 13px; font-weight: 500; margin-top: 6px; color: #334957; }
.task-cost { text-align: right; font-variant-numeric: tabular-nums; }
.task-cost > small { display: block; font-size: 12px; color: var(--muted); margin-bottom: 5px; }
.task-cost strong { font-size: 13px; color: #34445a; font-weight: 550; }
.task-cost strong small { font-size: 11px; color: var(--muted); font-weight: 400; }
.missing-cost { font-size: 12px; color: #8591a2; }
.task-payment { min-height: 30px; padding: 6px 10px; }
.reminder-note { display: flex; gap: 6px; align-items: flex-start; padding: 12px 16px; border-top: 1px solid #edf0f4; font-size: 12px; line-height: 1.7; color: var(--muted); }
.reminder-note > svg { flex: none; margin-top: 2px; }
.notification-panel { margin-top: 16px; }
.notification-history td { font-size: 12px; }
.delivery-server { max-width: 220px; white-space: normal; overflow-wrap: anywhere; color: #34465f; }
.delivery-result { max-width: 300px; white-space: normal; overflow-wrap: anywhere; line-height: 1.7; }
.notification-empty { padding: 20px 16px; border-top: 1px solid #edf0f4; color: #8b97a7; font-size: 12px; }
@media (max-width: 700px) {
  .reminder-task { grid-template-columns: minmax(0, 1fr) auto; gap: 14px; padding: 14px; }
  .task-information, .last-payment { grid-column: 1 / -1; }
  .last-payment { margin-top: -6px; }
  .last-payment strong { display: inline; margin-left: 7px; font-size: 12px; }
  .task-cost { text-align: left; }
  .task-cost > small { display: inline; margin-right: 7px; }
  .reminder-heading { gap: 12px; }
  .reminder-filters { width: 100%; }
  .reminder-filters button { flex: 1; justify-content: center; }
  .notification-history, .notification-history tbody { display: block; white-space: normal; }
  .notification-history thead { display: none; }
  .notification-history tr { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 8px 12px; padding: 14px; border-top: 1px solid #edf0f4; }
  .notification-history td { border: 0; padding: 0; max-width: none; }
  .delivery-server { grid-row: 1; grid-column: 1; }
  .delivery-status { grid-row: 1; grid-column: 2; text-align: right; }
  .delivery-date { grid-row: 2; grid-column: 1; }
  .delivery-attempts { grid-row: 2; grid-column: 2; color: #8b97a7; font-size: 11px; text-align: right; }
  .delivery-result { grid-column: 1 / -1; color: #8b97a7; font-size: 11px; }
}
</style>
