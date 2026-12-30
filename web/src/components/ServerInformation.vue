<script setup lang="ts">
import { computed } from "vue";
import { ArrowUpRight, Copy } from "@lucide/vue";
import type { Server } from "../models";
import { money, periods } from "../format";
import { monthlyCost, serverNotes, webLink } from "../serverPresentation";
import ServerInfoRow from "./ServerInfoRow.vue";
const props = defineProps<{ server: Server }>();
const emit = defineEmits<{ copy: [value: string] }>();
const extraAddresses = computed(() =>
  props.server.addresses.filter((a) => a.value !== props.server.ssh_host),
);
const monthly = computed(() => monthlyCost(props.server));
const notes = computed(() => serverNotes(props.server.notes));
const noteRows = computed(() => notes.value.rows.map(row => ({ ...row, href: webLink(row.value) })));
</script>
<template>
  <dl class="information-list">
    <ServerInfoRow label="连接地址"
      ><span class="copy-value"
        ><code>{{ server.ssh_host || "未填写" }}</code
        ><button
          v-if="server.ssh_host"
          class="icon-button"
          aria-label="复制连接地址"
          @click="emit('copy', server.ssh_host)"
        >
          <Copy :size="15" /></button></span
    ></ServerInfoRow>
    <ServerInfoRow
      v-for="address in extraAddresses"
      :key="address.value"
      :label="address.label || '其他 IP'"
      ><span class="copy-value"
        ><code>{{ address.value }}</code
        ><button
          class="icon-button"
          :aria-label="`复制 ${address.label || 'IP'}`"
          @click="emit('copy', address.value)"
        >
          <Copy :size="15" /></button></span
    ></ServerInfoRow>
    <ServerInfoRow label="SSH 端口">{{ server.ssh_port }}</ServerInfoRow>
    <ServerInfoRow label="登录用户名">{{
      server.ssh_user || "未填写"
    }}</ServerInfoRow>
    <slot name="credentials" />
  </dl>
  <slot name="credential-form" />
  <dl class="information-list divided">
    <ServerInfoRow label="服务商">{{
      server.provider || "未填写"
    }}</ServerInfoRow>
    <ServerInfoRow label="地区">{{ server.region || "未填写" }}</ServerInfoRow>
    <ServerInfoRow label="操作系统">{{ server.os || "未填写" }}</ServerInfoRow>
    <ServerInfoRow label="CPU">{{
      server.cpu ? `${server.cpu} vCPU` : "未填写"
    }}</ServerInfoRow>
    <ServerInfoRow label="内存">{{
      server.memory_mb ? `${server.memory_mb / 1024} GB` : "未填写"
    }}</ServerInfoRow>
    <ServerInfoRow label="硬盘">{{
      server.disk_gb ? `${server.disk_gb} GB` : "未填写"
    }}</ServerInfoRow>
  </dl>
  <dl class="information-list divided">
    <ServerInfoRow label="每月费用"
      ><strong>{{
        server.billing.period === 'free' ? '免费' : monthly === undefined
          ? "待补充"
          : money(Math.round(monthly), server.billing.currency)
      }}</strong
      ><small v-if="monthly !== undefined && server.billing.period !== 'free'">
        {{ server.billing.currency
        }}{{
          !["monthly", "usage", "free"].includes(server.billing.period)
            ? " · 折算"
            : ""
        }}</small
      ></ServerInfoRow
    >
    <ServerInfoRow
      v-if="!['monthly', 'usage', 'free'].includes(server.billing.period)"
      label="账期费用"
      >{{
        monthly === undefined
          ? "待补充"
          : money(server.billing.amount_minor, server.billing.currency)
      }}<small v-if="monthly !== undefined">
        {{ server.billing.currency }} ·
        {{ periods[server.billing.period].label }}</small
      ></ServerInfoRow
    >
    <ServerInfoRow v-else label="付款周期">{{
      periods[server.billing.period].label
    }}</ServerInfoRow>
    <ServerInfoRow label="下次付款日">{{
      server.billing.due_on || "未设置"
    }}</ServerInfoRow>
    <ServerInfoRow label="到期日期">{{
      server.billing.expires_on || "未设置"
    }}</ServerInfoRow>
    <ServerInfoRow label="自动续费">{{
      server.billing.auto_renew ? "已开启" : "未开启"
    }}</ServerInfoRow>
    <ServerInfoRow label="服务器用途">{{
      server.purpose || "未填写"
    }}</ServerInfoRow>
    <ServerInfoRow v-if="server.tags.length" label="标签">{{
      server.tags.join(" · ")
    }}</ServerInfoRow>
    <ServerInfoRow
      v-for="(row, index) in noteRows"
      :key="index"
      :label="row.label"
      ><a v-if="row.href" class="information-link" :href="row.href" target="_blank" rel="noopener noreferrer">{{ row.value }}<ArrowUpRight :size="13" /></a><template v-else>{{ row.value }}</template></ServerInfoRow
    >
    <ServerInfoRow v-if="notes.text" label="备注"
      ><span class="information-notes">{{ notes.text }}</span></ServerInfoRow
    >
  </dl>
</template>
<style scoped>
.information-list {
  margin: 0;
}
.divided {
  border-top: 1px solid #e5e7eb;
  margin-top: 10px;
  padding-top: 10px;
}
.copy-value {
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  gap: 6px;
  max-width: 100%;
}
code {
  font-size: 13px;
  overflow-wrap: anywhere;
  min-width: 0;
}
small {
  color: #6b7280;
  font-size: 11px;
  margin-left: 4px;
}
.copy-value .icon-button {
  width: 24px;
  height: 24px;
}
.information-notes {
  white-space: pre-wrap;
}
.information-link {
  display: inline-flex;
  align-items: baseline;
  gap: 3px;
  color: var(--accent-strong);
  overflow-wrap: anywhere;
}
.information-link:hover { text-decoration: underline; }
.information-link svg { flex: none; }
@media (max-width: 600px) {
  code {
    font-size: 12px;
  }
  .copy-value {
    gap: 4px;
  }
}
</style>
