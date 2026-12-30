<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { History, RefreshCw, Search, X } from "@lucide/vue";
import type { Audit, Server } from "../models";
import { timestamp } from "../format";
import { auditActionLabel, auditRows } from "../auditPresentation";
import TablePager from "./TablePager.vue";

const props = defineProps<{
  entries: Audit[];
  servers: Server[];
  timezone: string;
  loading: boolean;
}>();
const emit = defineEmits<{ refresh: []; open: [id: string] }>();
const query = ref("");
const action = ref("");
const page = ref(1);
const actions = computed(() => [...new Set(props.entries.map((entry) => entry.action))]
  .sort((a, b) => auditActionLabel(a).localeCompare(auditActionLabel(b), "zh-CN")));
const filtered = computed(() => auditRows(props.entries, props.servers, query.value, action.value));
const visible = computed(() => filtered.value.slice((page.value - 1) * 10, page.value * 10));
const hasFilters = computed(() => !!(query.value.trim() || action.value));
watch([query, action, () => props.entries, () => filtered.value.length], () => { page.value = 1; });
function reset() {
  query.value = "";
  action.value = "";
}
</script>

<template>
  <section class="panel audit-history">
    <header class="panel-header">
      <div><h3>最近操作<span class="count">{{ entries.length }}</span></h3>
        <p>最近 100 条记录，不包含明文凭据</p></div>
      <button class="icon-button" aria-label="刷新操作记录" title="刷新操作记录" :disabled="loading" @click="emit('refresh')">
        <RefreshCw :size="16" :class="{ spin: loading }" />
      </button>
    </header>
    <div v-if="entries.length" class="table-toolbar audit-toolbar">
      <label class="search-box"><Search :size="16" /><input v-model="query" aria-label="搜索操作记录" placeholder="搜索操作、服务器或对象…" />
        <button v-if="query" class="icon-button" aria-label="清除操作搜索" @click="query = ''"><X :size="14" /></button>
      </label>
      <div class="table-filters">
        <select v-model="action" aria-label="筛选操作类型"><option value="">所有操作</option>
          <option v-for="value in actions" :key="value" :value="value">{{ auditActionLabel(value) }}</option>
        </select>
        <button v-if="hasFilters" class="text-button" @click="reset">重置筛选</button>
      </div>
    </div>
    <div v-if="filtered.length" class="table-wrap">
      <table class="audit-table"><thead><tr><th>操作</th><th>对象</th><th>时间</th></tr></thead>
        <tbody><tr v-for="entry in visible" :key="entry.id">
          <td class="audit-action">{{ entry.actionLabel }}</td>
          <td class="audit-object">
            <button v-if="entry.serverId" class="audit-object-link" @click="emit('open', entry.serverId)">{{ entry.objectLabel }}</button>
            <span v-else :title="entry.object_id">{{ entry.objectLabel }}</span>
          </td>
          <td class="audit-time">{{ timestamp(entry.created_at, timezone, true) }}</td>
        </tr></tbody>
      </table>
    </div>
    <div v-else class="empty compact">
      <History :size="26" />
      <h3>{{ hasFilters ? '没有匹配的操作记录' : '还没有操作记录' }}</h3>
      <button v-if="hasFilters" class="text-button" @click="reset">清除筛选</button>
      <p v-else>资产修改、付款和凭据操作会显示在这里。</p>
    </div>
    <TablePager v-if="entries.length" v-model:page="page" :total="filtered.length" />
  </section>
</template>

<style scoped>
.audit-toolbar .search-box { max-width: 380px; }
.audit-table td { font-size: 13px; }
.audit-action { color: #43536b; }
.audit-object { white-space: normal; overflow-wrap: anywhere; max-width: 340px; }
.audit-object-link { border: 0; padding: 0; background: none; text-align: left; color: var(--accent-strong); font-size: 13px; overflow-wrap: anywhere; }
.audit-object-link:hover { text-decoration: underline; }
.audit-table th:last-child,
.audit-table .audit-time { text-align: right; }
.audit-table .audit-time { font-variant-numeric: tabular-nums; color: #8190a3; font-size: 12px; }
@media (max-width: 700px) {
  .audit-table, .audit-table tbody { display: block; white-space: normal; }
  .audit-table thead { display: none; }
  .audit-table tr { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 7px 12px; padding: 13px 14px; border-top: 1px solid #edf0f4; }
  .audit-table td { border: 0; padding: 0; min-width: 0; max-width: none; }
  .audit-action { grid-row: 1; grid-column: 1; }
  .audit-table .audit-time { grid-row: 1; grid-column: 2; font-size: 10px; }
  .audit-table .audit-object { grid-row: 2; grid-column: 1 / -1; color: #7b8b9e; font-size: 12px; }
}
</style>
