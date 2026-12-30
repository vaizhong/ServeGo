<script setup lang="ts">
import { CheckCircle2 } from "@lucide/vue";
import { money, periods } from "../format";
import type { InventoryRecord } from "../inventoryCsv";

defineProps<{ records: InventoryRecord[] }>();
</script>

<template>
  <div class="preview">
    <p role="status"><CheckCircle2 :size="16" />{{ records.length }} 台通过校验，请核对账期和日期</p>
    <div class="rows" tabindex="0" aria-label="资产导入预览">
      <table>
        <thead>
          <tr><th>行</th><th>服务器 / 服务商</th><th>账期金额</th><th>付款 / 到期</th></tr>
        </thead>
        <tbody>
          <tr v-for="{ line, data } in records" :key="line">
            <td>{{ line }}</td>
            <td>
              <strong>{{ data.name }}</strong>
              <small>{{ [data.provider, data.region].filter(Boolean).join(' · ') || '—' }}</small>
              <small v-if="data.ips.length || data.ssh_host">{{ data.ssh_host || data.ips.join(' · ') }}</small>
              <small v-if="data.status === 'archived'">已归档</small>
            </td>
            <td>
              <span v-if="data.billing.period === 'free'">免费</span>
              <span v-else-if="data.billing.amount_minor">{{ money(data.billing.amount_minor, data.billing.currency) }} {{ data.billing.currency }}</span>
              <span v-else>待补充</span>
              <small v-if="data.billing.period !== 'free'">{{ periods[data.billing.period].label }}{{ data.billing.auto_renew ? ' · 自动续费' : '' }}</small>
            </td>
            <td>
              <span>付款 {{ data.billing.due_on || '未设置' }}</span>
              <small>到期 {{ data.billing.expires_on || '未设置' }}</small>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped>
.preview > p { display: flex; align-items: center; gap: 6px; font-size: 12px; color: #21745d; margin-bottom: 12px; }
.rows { max-height: 44dvh; overflow: auto; border: 1px solid var(--line); border-radius: 7px; }
.rows th { position: sticky; top: 0; background: #f5f7fa; }
.rows th, .rows td { font-size: 12px; padding: 10px; vertical-align: top; white-space: normal; font-variant-numeric: tabular-nums; }
.rows td:nth-child(2) { max-width: 190px; overflow-wrap: anywhere; }
.rows small { display: block; font-size: 11px; color: #637186; margin-top: 5px; }
.rows tr:last-child td { border-bottom: 0; }
@media (max-width: 540px) {
  .rows table, .rows tbody { display: block; }
  .rows thead { display: none; }
  .rows tr { display: grid; grid-template-columns: minmax(0, 1fr) auto; padding: 12px; gap: 10px; }
  .rows tr + tr { border-top: 1px solid var(--line); }
  .rows td { padding: 0; border: 0; overflow-wrap: anywhere; }
  .rows td:first-child { grid-column: 2; grid-row: 1; text-align: right; color: #69778a; }
  .rows td:first-child::after { content: " 行"; }
  .rows td:last-child { text-align: right; }
}
</style>
