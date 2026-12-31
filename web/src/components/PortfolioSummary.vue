<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { money } from "../format";
import type { Server } from "../models";
import { regionalCosts, type PortfolioCosts } from "../serverPresentation";
const props = defineProps<{
  view: string;
  filtered: boolean;
  costs: PortfolioCosts;
  due: number;
  paidLabel: string;
  paidTotals: [string, number][];
  servers: Server[];
}>();
const emit = defineEmits<{ due: []; missing: [] }>();
const currency = ref(props.costs.budgets[0]?.currency || "");
watch(
  () => props.costs.budgets,
  (values) => {
    if (!values.some((v) => v.currency === currency.value))
      currency.value = values[0]?.currency || "";
  },
);
const regions = computed(() => regionalCosts(props.servers, currency.value));
const emptyBudgetLabel = computed(() => props.costs.state === "free" ? "免费" : props.costs.state === "missing" ? "待补充" : "—");
</script>
<template>
  <section :class="['portfolio-summary', { 'has-regions': regions.length > 0 }]" aria-label="服务器成本统计">
    <header class="summary-heading">
      <span>{{ filtered ? '筛选结果成本' : '服务器成本统计' }}</span>
      <small v-if="filtered">仅在用资产计入预算</small>
      <button
        v-else-if="view === 'assets' && due"
        class="summary-due"
        @click="emit('due')"
      >
        {{ due }} 台近期需续费 →</button
      ><small v-else-if="view === 'assets'">按币种分别统计</small>
    </header>
    <div class="summary-metrics">
      <div v-if="view === 'assets'">
        <span>服务器总数</span><strong>{{ servers.length }} <small>台</small></strong>
        <p>
          {{ costs.active }} 台在用<span v-if="servers.length > costs.active">
            · {{ servers.length - costs.active }} 台已归档</span
          ><span v-if="costs.free"> · {{ costs.free }} 台免费</span>
        </p>
      </div>
      <div>
        <span>月均预算</span
        ><strong v-for="budget in costs.budgets" :key="budget.currency"
          >{{ money(budget.monthly, budget.currency) }}
          <small>{{ budget.currency }}</small></strong
        ><strong v-if="!costs.budgets.length">{{ emptyBudgetLabel }}</strong>
        <p v-if="costs.state === 'empty'">暂无在用资产</p>
      </div>
      <div>
        <span>预计年费</span
        ><strong v-for="budget in costs.budgets" :key="budget.currency"
          >{{ money(budget.annual, budget.currency) }}
          <small>{{ budget.currency }}</small></strong
        ><strong v-if="!costs.budgets.length">{{ emptyBudgetLabel }}</strong>
      </div>
      <div v-if="view === 'billing'" class="paid-metric">
        <span>{{ paidLabel }}实付</span
        ><strong v-for="[code, total] in paidTotals" :key="code"
          >{{ money(total, code) }} <small>{{ code }}</small></strong
        ><strong v-if="!paidTotals.length" class="no-paid-records">暂无记录</strong>
      </div>
    </div>
    <div v-if="regions.length" class="region-costs">
      <div class="chart-heading">
        <span>各地区月均费用</span
        ><select
          v-if="costs.budgets.length > 1"
          v-model="currency"
          aria-label="地区费用币种"
        >
          <option v-for="budget in costs.budgets" :key="budget.currency">
            {{ budget.currency }}
          </option></select
        ><small v-else>{{ currency }}</small>
      </div>
      <div v-for="region in regions" :key="region.label" class="region-cost">
        <span :title="region.label">{{ region.label }}</span>
        <div class="bar-track">
          <span :style="{ width: region.width + '%' }"></span>
        </div>
        <strong>{{ money(region.amount, currency) }}</strong>
      </div>
    </div>
    <footer v-if="costs.missing" class="summary-incomplete">
      <strong v-if="filtered">{{ costs.missing }} 台费用待补充</strong>
      <button v-else @click="emit('missing')">{{ costs.missing }} 台费用待补充 <span aria-hidden="true">→</span></button>
      <span>{{ costs.budgets.length ? '这些资产尚未计入预算' : '填写费用后自动汇总预算' }}</span>
    </footer>
  </section>
</template>
<style scoped>
.portfolio-summary {
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  padding: 19px 18px;
  margin-bottom: 16px;
}
.summary-heading,
.chart-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  color: #6b7280;
  font-size: 13px;
}
.summary-heading small {
  font-size: 12px;
  color: #87909d;
}
.summary-heading > span { color: #263b45; font-size: 14px; font-weight: 600; }
.summary-due {
  border: 0;
  background: none;
  color: #905511;
  padding: 0;
  font-size: 12px;
}
.summary-metrics {
  display: flex;
  flex-wrap: wrap;
  gap: 18px;
  margin-top: 12px;
}
.summary-metrics > div { flex: 1 1 0; min-width: min-content; }
.paid-metric > span { white-space: nowrap; }
.summary-metrics > div > span {
  display: block;
  color: #656d78;
  font-size: 12px;
  margin-bottom: 6px;
}
.summary-metrics strong {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  column-gap: 4px;
  white-space: nowrap;
  font-size: 20px;
  line-height: 1.35;
  color: #173c39;
  font-weight: 650;
  letter-spacing: -0.4px;
  font-variant-numeric: tabular-nums;
}
.summary-metrics strong + strong { margin-top: 3px; }
.summary-metrics .no-paid-records { font-size: 16px; font-weight: 500; color: #8490a2; }
.summary-incomplete {
  grid-column: 1 / -1;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 14px;
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid #edf0f4;
  color: #8a96a7;
  font-size: 11px;
}
.summary-incomplete button { padding: 0; border: 0; background: none; color: #a0733e; font: inherit; }
.summary-incomplete button:hover { text-decoration: underline; }
.summary-metrics strong small {
  font-size: 12px;
  font-weight: 400;
  color: #6b7280;
  letter-spacing: 0;
}
.summary-metrics p {
  font-size: 11px;
  line-height: 1.6;
  color: #858d97;
  margin-top: 5px;
}
.region-costs {
  display: grid;
  grid-template-columns: 115px minmax(0, 1fr) minmax(75px, max-content);
  column-gap: 12px;
  border-top: 1px solid #e5e7eb;
  margin-top: 12px;
  padding-top: 12px;
}
.chart-heading {
  grid-column: 1 / -1;
  font-size: 12px;
  margin-bottom: 9px;
}
.chart-heading select {
  border: 1px solid #dfe3e8;
  border-radius: 5px;
  background: #fff;
  color: #5e6671;
  font-size: 11px;
  padding: 3px 8px;
}
.region-cost {
  display: grid;
  grid-column: 1 / -1;
  grid-template-columns: subgrid;
  align-items: center;
  margin-top: 7px;
  font-size: 12px;
  color: #424a55;
}
.region-cost > span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.bar-track {
  height: 14px;
  background: #eaf3f0;
  border-radius: 3px;
}
.bar-track > span {
  display: block;
  height: 100%;
  background: #399083;
  border-radius: 3px;
}
.region-cost strong {
  text-align: right;
  font-size: 12px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}
@media (min-width: 1101px) {
  .portfolio-summary.has-regions {
    display: grid;
    grid-template-columns: minmax(0, 1.3fr) minmax(0, 1fr);
    column-gap: 22px;
    align-items: start;
  }
  .summary-heading {
    grid-column: 1 / -1;
    margin-bottom: 14px;
  }
  .summary-metrics {
    margin-top: 0;
  }
  .region-costs {
    margin-top: 0;
    padding: 0 0 0 22px;
    border-top: 0;
    border-left: 1px solid #e5e7eb;
    grid-template-columns: 90px minmax(0, 1fr) minmax(65px, max-content);
    column-gap: 10px;
  }
}
@media (max-width: 700px) {
  .portfolio-summary {
    padding: 14px;
  }
  .summary-metrics {
    gap: 12px;
  }
  .summary-metrics strong {
    font-size: 17px;
  }
  .summary-metrics > div > span {
    font-size: 11px;
  }
  .summary-metrics strong small {
    display: block;
    font-size: 10px;
  }
  .summary-metrics p {
    font-size: 10px;
  }
  .region-costs {
    grid-template-columns: 85px minmax(0, 1fr) minmax(65px, max-content);
    column-gap: 9px;
  }
  .region-cost {
    font-size: 11px;
  }
  .bar-track {
    height: 13px;
  }
  .summary-heading {
    font-size: 12px;
  }
  .summary-due {
    font-size: 11px;
  }
  .summary-metrics .paid-metric {
    order: -1;
    flex-basis: 100%;
    display: flex;
    flex-wrap: wrap;
    gap: 3px 16px;
  }
  .summary-metrics .paid-metric > span { flex-basis: 100%; margin: 0; }
  .paid-metric strong + strong { margin-top: 0; }
}
</style>
