<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useId, useTemplateRef } from "vue";
import { Check, RefreshCw, Search, SlidersHorizontal, X } from "@lucide/vue";
import { periods } from "../format";
import type { Server } from "../models";
import { hasFilters, type DateFilter, type ServerFilters, type ServerSort } from "../serverList";

const props = defineProps<{
  servers: Server[];
  counts: Record<DateFilter, number>;
  matched: number;
  loading: boolean;
}>();
const filters = defineModel<ServerFilters>({ required: true });
const sort = defineModel<ServerSort>("sort", { required: true });
const emit = defineEmits<{ refresh: []; reset: []; openOnly: [] }>();
const expanded = ref(false);
const field = useTemplateRef("field");
const panelId = useId();
const statuses = { active: "使用中", archived: "已归档", "": "所有状态" };
const ranges = computed(() => [
  { key: "all", label: statuses[filters.value.status], hint: "查看当前状态下的所有服务器" },
  { key: "due", label: "近期", hint: "已逾期和未来 30 天的付款或到期提醒" },
  { key: "overdue", label: "已逾期", hint: "有日期早于今天的在用服务器" },
  { key: "undated", label: "未设日期", hint: "付款日和到期日均未设置的在用服务器" },
] as const);
const visibleRanges = computed(() =>
  filters.value.status === "archived" ? ranges.value.slice(0, 1) : ranges.value,
);
function choices(key: "provider" | "region") {
  return [...new Set(props.servers.map((s) => s[key]).filter(Boolean))]
    .sort((a, b) => a.localeCompare(b, "zh-CN", { numeric: true }));
}
const providers = computed(() => choices("provider"));
const regions = computed(() => choices("region"));
const selected = computed(() => {
  const { status, provider, region, period, missingPriceOnly } = filters.value;
  return ([
    { label: status === "active" ? "" : statuses[status], clear: { status: "active" } },
    { label: provider, clear: { provider: "" } },
    { label: region, clear: { region: "" } },
    { label: period && periods[period].label, clear: { period: "" } },
    { label: missingPriceOnly ? "费用待补" : "", clear: { missingPriceOnly: false } },
  ] as const).filter((chip) => chip.label);
});
const filtered = computed(() => hasFilters(filters.value));
function change(patch: Partial<ServerFilters>) {
  filters.value = { ...filters.value, ...patch };
}
function searchShortcut(event: KeyboardEvent) {
  if (event.key !== "/" || event.ctrlKey || event.metaKey || event.altKey || event.isComposing ||
      event.defaultPrevented || document.querySelector("dialog[open]")) return;
  if (event.target instanceof HTMLElement &&
      (event.target.isContentEditable || event.target.matches("input, textarea, select"))) return;
  event.preventDefault();
  field.value?.focus();
  field.value?.select();
}
function clearQuery() {
  change({ query: "" });
  field.value?.focus();
}
function openOnly(event: KeyboardEvent) {
  if (event.isComposing || !filters.value.query.trim() || props.matched !== 1) return;
  // Enter would otherwise also activate the dialog's newly focused close button.
  event.preventDefault();
  emit("openOnly");
}
onMounted(() => document.addEventListener("keydown", searchShortcut));
onBeforeUnmount(() => document.removeEventListener("keydown", searchShortcut));
</script>

<template>
  <div class="asset-tools">
    <div class="asset-tools-main">
      <div class="date-filters" role="group" aria-label="按续费日期筛选">
        <button v-for="item in visibleRanges" :key="item.key" type="button"
          :class="item.key" :aria-pressed="filters.date === item.key" :title="item.hint"
          @click="change({ date: item.key })">
          {{ item.label }}<span>{{ counts[item.key] }}</span>
        </button>
      </div>
      <div class="tool-actions">
        <div class="asset-search">
          <Search :size="16" aria-hidden="true" />
          <input ref="field" :value="filters.query" aria-label="搜索服务器" aria-keyshortcuts="/"
            placeholder="搜索名称、IP 或标签" enterkeyhint="go" autocomplete="off" spellcheck="false"
            title="空格分隔多个关键词，可按名称、地址、地区、服务商、用途、系统或标签搜索"
            @input="change({ query: ($event.target as HTMLInputElement).value })"
            @keydown.esc="!$event.isComposing && clearQuery()" @keydown.enter="openOnly" />
          <button v-if="filters.query" class="icon-button" aria-label="清除搜索" @click="clearQuery">
            <X :size="14" />
          </button>
          <kbd v-else title="按 / 搜索服务器">/</kbd>
        </div>
        <button class="button secondary expand" :class="{ applied: selected.length }"
          :aria-expanded="expanded" :aria-controls="panelId" aria-label="筛选与排序"
          @click="expanded = !expanded">
          <SlidersHorizontal :size="15" />筛选<span v-if="selected.length">{{ selected.length }}</span>
        </button>
        <button class="icon-button refresh" aria-label="刷新资产" title="刷新资产"
          :disabled="loading" @click="emit('refresh')">
          <RefreshCw :size="16" :class="{ spin: loading }" />
        </button>
      </div>
    </div>
    <div v-show="expanded" :id="panelId" class="filter-options">
      <label>资产状态
        <select :value="filters.status" aria-label="筛选资产状态"
          @change="change({ status: ($event.target as HTMLSelectElement).value as ServerFilters['status'], date: 'all' })">
          <option v-for="(label, status) in statuses" :key="status" :value="status">{{ label }}</option>
        </select>
      </label>
      <label>服务商
        <select :value="filters.provider" aria-label="筛选服务商"
          @change="change({ provider: ($event.target as HTMLSelectElement).value })">
          <option value="">所有服务商</option>
          <option v-for="value in providers" :key="value" :value="value">{{ value }}</option>
        </select>
      </label>
      <label>地区
        <select :value="filters.region" aria-label="筛选地区"
          @change="change({ region: ($event.target as HTMLSelectElement).value })">
          <option value="">所有地区</option>
          <option v-for="value in regions" :key="value" :value="value">{{ value }}</option>
        </select>
      </label>
      <label>付款周期
        <select :value="filters.period" aria-label="筛选付款周期"
          @change="change({ period: ($event.target as HTMLSelectElement).value })">
          <option value="">全部周期</option>
          <option v-for="(period, code) in periods" :key="code" :value="code">{{ period.label }}</option>
        </select>
      </label>
      <label>排序方式
        <select v-model="sort" aria-label="资产排序">
          <option :value="{ key: 'date', direction: 'asc' }">日期近到远</option>
          <option :value="{ key: 'date', direction: 'desc' }">日期远到近</option>
          <option :value="{ key: 'name', direction: 'asc' }">名称正序</option>
          <option :value="{ key: 'name', direction: 'desc' }">名称倒序</option>
        </select>
      </label>
      <label class="missing"><input type="checkbox" :checked="filters.missingPriceOnly"
        @change="change({ missingPriceOnly: ($event.target as HTMLInputElement).checked })" />费用待补</label>
    </div>
    <div v-if="filtered || expanded" class="filter-summary">
      <span role="status" aria-live="polite">匹配 {{ matched }} 台</span>
      <span v-if="filters.date === 'due'" class="scope-hint">逾期及未来 30 天</span>
      <button v-for="chip in selected" :key="Object.keys(chip.clear)[0]" class="filter-chip"
        :aria-label="'取消筛选 ' + chip.label" @click="change(chip.clear)">
        <span>{{ chip.label }}</span><X :size="12" />
      </button>
      <span v-if="filters.query.trim() && matched === 1" class="enter-hint">回车查看详情</span>
      <div class="filter-actions">
        <button v-if="filtered" class="text-button" @click="emit('reset')">重置筛选</button>
        <button v-if="expanded" class="text-button done" @click="expanded = false"><Check :size="14" />完成</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.asset-tools { padding: 0 18px; }
.asset-tools-main, .date-filters, .tool-actions, .asset-search, .filter-summary, .filter-actions {
  display: flex;
  align-items: center;
}
.asset-tools-main { justify-content: space-between; gap: 12px; }
.date-filters { min-width: 0; gap: 22px; }
.date-filters button {
  display: flex;
  gap: 6px;
  align-items: center;
  min-height: 64px;
  white-space: nowrap;
  background: transparent;
  border: 0;
  border-bottom: 2px solid transparent;
  font-size: 13px;
  color: #526474;
  padding: 2px 1px 0;
}
.date-filters button:hover { color: var(--accent); }
.date-filters button[aria-pressed="true"] {
  color: var(--accent-strong);
  border-color: var(--accent);
  font-weight: 650;
}
.date-filters span, .expand span {
  background: #eff3f5;
  border-radius: 5px;
  padding: 1px 6px;
  color: #536675;
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.date-filters .overdue span { background: #fff0ed; color: #b44331; }
.date-filters button[aria-pressed="true"] span, .expand span {
  color: var(--accent-strong);
  background: #ddf3ec;
}
.tool-actions { justify-content: flex-end; min-width: 0; gap: 8px; }
.asset-search {
  width: clamp(220px, 22vw, 330px);
  gap: 8px;
  padding: 0 9px;
  border-radius: 7px;
  border: 1px solid #dde6e8;
  background: #f9fbfb;
  color: #647986;
  min-width: 0;
}
.asset-search svg { flex: none; }
.asset-search input { height: 34px; width: 100%; min-width: 0; padding: 0; font-size: 13px; border: 0; color: #243c46; background: none; box-shadow: none !important; }
.asset-search input::placeholder { color: #73828f; }
.asset-search:focus-within { background: white; border-color: var(--accent); box-shadow: 0 0 0 3px #127b7017; }
.asset-search .icon-button { margin-right: -6px; }
kbd { font: 12px system-ui; padding: 1px 6px; border-radius: 4px; border: 1px solid var(--line); background: white; }
.expand { min-height: 36px; gap: 6px; }
.expand[aria-expanded="true"], .expand.applied { color: var(--accent-strong); border-color: #add6cd; background: #f4faf8; }
.refresh { height: 36px; width: 34px; }
.filter-options {
  border-top: 1px solid #ecf0f2;
  padding: 14px 0;
  display: grid;
  align-items: end;
  gap: 12px;
  grid-template-columns: repeat(5, minmax(0,1fr)) auto;
}
.filter-options label { min-width: 0; }
.filter-options select { text-overflow: ellipsis; }
.filter-options .missing { display: flex; min-height: 36px; gap: 6px; align-items: center; cursor: pointer; }
.missing input { margin: 0; }
.filter-summary { flex-wrap: wrap; gap: 6px 9px; font-size: 12px; color: var(--muted); padding: 10px 0; border-top: 1px solid #ecf0f2; }
.filter-actions { margin-left: auto; gap: 16px; }
.filter-actions button { min-height: 28px; font-size: 12px; }
.done { color: var(--accent-strong); font-weight: 600; }
.filter-chip { display: inline-flex; align-items: center; gap: 5px; border-radius: 5px; border: 1px solid #d8eae6; background: #eff9f6; color: #145f57; padding: 4px 7px; max-width: 100%; }
.filter-chip span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.filter-chip svg { flex: none; }
@container inventory (max-width: 860px) {
  .date-filters { gap: 13px; }
  .filter-options { grid-template-columns: repeat(3, minmax(0,1fr)); }
}
@container inventory (max-width: 760px) {
  .asset-tools-main { flex-direction: column-reverse; align-items: stretch; gap: 3px; }
  .asset-tools { padding: 12px 14px 0; }
  .tool-actions { width: 100%; gap: 6px; }
  .asset-search { flex: 1; }
  .date-filters { gap: 16px; flex-wrap: wrap; row-gap: 0; }
  .date-filters button { min-height: 42px; }
  .enter-hint, kbd { display: none; }
}
@container inventory (max-width: 480px) {
  .filter-options { grid-template-columns: repeat(2, minmax(0,1fr)); }
  .date-filters { gap: 4px; justify-content: space-between; }
  .date-filters button { gap: 4px; font-size: 12px; }
  .date-filters span { padding: 1px 4px; font-size: 11px; }
  .asset-search input { font-size: 13px; }
  .asset-search input::placeholder { text-overflow: ellipsis; }
  .asset-tools { padding-inline: 12px; }
  .expand { padding: 6px 10px; }
  .filter-actions button, .filter-chip { min-height: 32px; }
}
@container inventory (max-width: 325px) {
  .date-filters button { font-size: 11px; gap: 3px; }
  .date-filters span { padding: 1px 3px; }
  .asset-tools { padding-inline: 9px; }
  .expand { padding: 6px 7px; }
  .asset-search { gap: 4px; padding-inline: 6px; }
  .asset-search input::placeholder { font-size: 11px; }
  .refresh { width: 28px; }
}
</style>
