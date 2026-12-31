<script setup lang="ts">
import { computed } from "vue";
import { ArrowUpRight, Copy, Cpu, Network, NotebookText } from "@lucide/vue";
import type { Server } from "../models";
import { serverNotes, webLink } from "../serverPresentation";
import ServerInfoRow from "./ServerInfoRow.vue";

const props = defineProps<{ server: Server }>();
const emit = defineEmits<{ copy: [value: string] }>();
const extraAddresses = computed(() =>
  props.server.addresses.filter((a) => a.value !== props.server.ssh_host),
);
const notes = computed(() => serverNotes(props.server.notes));
const noteRows = computed(() => notes.value.rows.map(row => ({ ...row, href: webLink(row.value) })));
</script>
<template>
  <div class="info-columns">
    <section class="info-section">
      <h3><Network :size="16" />连接信息</h3>
      <dl>
        <ServerInfoRow v-if="server.ssh_host || !extraAddresses.length" label="连接地址">
          <span v-if="server.ssh_host" class="copy-value">
            <code>{{ server.ssh_host }}</code>
            <button class="icon-button" aria-label="复制连接地址" title="复制连接地址" @click="emit('copy', server.ssh_host)">
              <Copy :size="15" />
            </button>
          </span>
          <span v-else class="empty-field">未填写</span>
        </ServerInfoRow>
        <ServerInfoRow v-for="address in extraAddresses" :key="address.value"
          :label="address.label || (address.value.includes(':') ? 'IPv6' : 'IPv4')">
          <span class="copy-value">
            <code>{{ address.value }}</code>
            <button class="icon-button" :aria-label="'复制 ' + (address.label || address.value)"
              :title="'复制 ' + address.value" @click="emit('copy', address.value)">
              <Copy :size="15" />
            </button>
          </span>
        </ServerInfoRow>
        <ServerInfoRow label="SSH 端口">{{ server.ssh_port }}</ServerInfoRow>
        <ServerInfoRow label="登录用户名">
          <span v-if="server.ssh_user" class="copy-value">
            <code>{{ server.ssh_user }}</code>
            <button class="icon-button" aria-label="复制登录用户名" title="复制登录用户名" @click="emit('copy', server.ssh_user)">
              <Copy :size="15" />
            </button>
          </span>
          <span v-else class="empty-field">未填写</span>
        </ServerInfoRow>
        <slot name="credentials" />
      </dl>
    </section>
    <section class="info-section">
      <h3><Cpu :size="16" />配置与用途</h3>
      <dl class="hardware">
        <div><dt>CPU</dt><dd>{{ server.cpu ? `${server.cpu} vCPU` : "—" }}</dd></div>
        <div><dt>内存</dt><dd>{{ server.memory_mb ? `${server.memory_mb / 1024} GB` : "—" }}</dd></div>
        <div><dt>硬盘</dt><dd>{{ server.disk_gb ? `${server.disk_gb} GB` : "—" }}</dd></div>
      </dl>
      <dl>
        <ServerInfoRow label="操作系统">{{ server.os || "未填写" }}</ServerInfoRow>
        <ServerInfoRow label="服务器用途">{{ server.purpose || "未填写" }}</ServerInfoRow>
        <ServerInfoRow v-if="server.tags.length" label="标签">
          <span class="tags"><span v-for="tag in server.tags" :key="tag">{{ tag }}</span></span>
        </ServerInfoRow>
      </dl>
    </section>
  </div>
  <slot name="credential-form" />
  <section v-if="noteRows.length || notes.text" class="info-section extra-info">
    <h3><NotebookText :size="16" />补充信息</h3>
    <dl>
      <ServerInfoRow v-for="(row, index) in noteRows" :key="index" :label="row.label">
        <a v-if="row.href" class="information-link" :href="row.href" target="_blank" rel="noopener noreferrer">
          {{ row.value }}<ArrowUpRight :size="13" />
        </a>
        <template v-else>{{ row.value }}</template>
      </ServerInfoRow>
      <ServerInfoRow v-if="notes.text" label="备注">
        <span class="information-notes">{{ notes.text }}</span>
      </ServerInfoRow>
    </dl>
  </section>
</template>
<style scoped>
.info-section { margin-top: 16px; }
.info-columns { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
.info-section + .info-section { padding-left: 22px; border-left: 1px solid var(--line); }
.info-columns .info-section:first-child { padding-right: 18px; }
.extra-info { padding-top: 14px; border-top: 1px solid var(--line); }
h3 { display: flex; align-items: center; gap: 7px; margin-bottom: 8px; color: #203e4a; }
h3 svg, .information-link { color: var(--accent-strong); }
dl { margin: 0; }
.copy-value { display: inline-flex; align-items: center; gap: 6px; max-width: 100%; }
code { font-size: 13px; overflow-wrap: anywhere; min-width: 0; }
.copy-value .icon-button { width: 28px; height: 28px; }
.empty-field, .hardware dt { color: var(--muted); }
.hardware { display: grid; grid-template-columns: repeat(3, minmax(0,1fr)); gap: 8px; margin: 12px 0 6px; }
.hardware > div { display: flex; flex-direction: column; gap: 4px; }
.hardware dt { font-size: 12px; }
.hardware dd { margin: 0; color: #263d47; font-size: 13px; font-weight: 600; overflow-wrap: anywhere; }
.tags { display: flex; flex-wrap: wrap; gap: 5px; }
.tags > span { max-width: 100%; padding: 1px 7px; border-radius: 5px; background: #eef3f6; color: #435866; font-size: 12px; }
.information-notes { white-space: pre-wrap; }
.information-link { display: inline-flex; align-items: baseline; gap: 3px; overflow-wrap: anywhere; }
.information-link:hover { text-decoration: underline; }
.information-link svg { flex: none; }
@media (max-width: 680px) {
  .info-columns { grid-template-columns: minmax(0, 1fr); }
  .info-columns .info-section:first-child { padding-right: 0; }
  .info-section + .info-section { padding: 14px 0 0; border: none; border-top: 1px solid var(--line); }
  .copy-value { gap: 4px; }
  .copy-value .icon-button { width: 34px; height: 34px; }
  code { font-size: 12px; }
}
</style>
