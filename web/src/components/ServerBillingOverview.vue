<script setup lang="ts">
import { computed } from "vue";
import { money, periods, remaining } from "../format";
import type { RenewalEvent, Server } from "../models";
import { monthlyCost } from "../serverPresentation";

const props = defineProps<{ server: Server; events: RenewalEvent[] }>();
const billing = computed(() => props.server.billing);
const monthly = computed(() => monthlyCost(props.server));
const dates = computed(() => [
  { label: "下次付款日", value: billing.value.due_on },
  { label: "实际到期日", value: billing.value.expires_on },
].map((date) => ({
  ...date,
  days: props.events.find((event) => event.due_on === date.value)?.days,
})));
</script>

<template>
  <dl class="billing-overview" aria-label="费用与续费">
    <div class="cost">
      <dt>{{ billing.period === "usage" ? "月预算" : "月均费用" }}</dt>
      <dd>
        <strong v-if="billing.period === 'free'">免费</strong>
        <strong v-else-if="monthly === undefined">费用待补</strong>
        <strong v-else>{{ money(Math.round(monthly), billing.currency) }} <small>{{ billing.currency }}</small></strong>
      </dd>
      <dd v-if="billing.period !== 'free'" class="period">
        {{ billing.period === "usage" ? "按量计费" : periods[billing.period].label }}
        <template v-if="monthly !== undefined && periods[billing.period].months > 1">
          · {{ money(billing.amount_minor, billing.currency) }}
        </template>
      </dd>
    </div>
    <div v-for="date in dates" :key="date.label"
      :class="{ late: date.days !== undefined && date.days < 0, soon: date.days !== undefined && date.days >= 0 && date.days <= 7 }">
      <dt>{{ date.label }}</dt>
      <dd>
        <time v-if="date.value" :datetime="date.value">{{ date.value }}</time>
        <span v-else>未设置</span>
      </dd>
      <dd v-if="date.days !== undefined" class="interval">{{ remaining(date.days) }}</dd>
    </div>
  </dl>
</template>

<style scoped>
.billing-overview {
  display: grid;
  grid-template-columns: 1.15fr 1fr 1fr;
  margin: 0;
  padding: 14px 0;
  border-radius: 9px;
  background: #f2f8f7;
  color: #183d43;
  font-variant-numeric: tabular-nums;
}
.billing-overview > div { min-width: 0; padding: 0 18px; }
.billing-overview > div + div { border-left: 1px solid #dce9e6; }
.billing-overview dt, .period, .interval, small { color: #536e73; font-size: 12px; font-weight: 400; }
.billing-overview dd { margin: 5px 0 0; overflow-wrap: anywhere; }
strong, time { font-size: 17px; font-weight: 650; line-height: 1.35; }
.late time, .late .interval { color: #a8382c; }
.soon .interval { color: #8a5009; }
@media (max-width: 600px) {
  .billing-overview { grid-template-columns: repeat(2, minmax(0,1fr)); padding: 12px 0; }
  .billing-overview > div { padding-inline: 13px; }
  .billing-overview .cost {
    grid-column: 1 / -1;
    display: flex;
    align-items: baseline;
    flex-wrap: wrap;
    gap: 4px 10px;
    padding: 0 0 10px;
    margin: 0 13px 10px;
    border-bottom: 1px solid #dce9e6;
  }
  .billing-overview .cost + div { border: none; }
  .billing-overview .cost dd { margin: 0; }
  .billing-overview dd { margin-top: 3px; }
  .billing-overview .cost .period { margin-left: auto; }
  time { font-size: 15px; }
}
</style>
