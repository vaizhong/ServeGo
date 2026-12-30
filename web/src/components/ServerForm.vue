<script setup lang="ts">
import { computed, reactive, ref, useId, watch } from "vue";
import { ChevronDown, Plus, Trash2 } from "@lucide/vue";
import { message, request } from "../api";
import { amountText, currencies, parseAmount, periods } from "../format";
import type { Server, ServerInput } from "../models";
import type { RecognizedServer } from "../serverRecognition";
import ServerPasteImport from "./ServerPasteImport.vue";
import { serverPasteText } from "../serverPasteText";

const props = defineProps<{ server?: Server }>();
const emit = defineEmits<{ saved: [server: Server]; cancel: [] }>();
const initial: ServerInput = props.server
  ? JSON.parse(JSON.stringify(props.server))
  : {
      name: "",
      provider: "",
      region: "",
      purpose: "",
      os: "",
      cpu: 0,
      memory_mb: 0,
      disk_gb: 0,
      tags: [],
      notes: "",
      status: "active",
      ssh_host: "",
      ssh_port: 22,
      ssh_user: "root",
      addresses: [],
      billing: {
        currency: "USD",
        amount_minor: 0,
        period: "monthly",
        due_on: "",
        expires_on: "",
        auto_renew: false,
      },
    };
const form = reactive(initial);
const amount = ref(
  amountText(form.billing.amount_minor, form.billing.currency),
);
const tags = ref(form.tags.join(", "));
const memoryGB = ref(form.memory_mb / 1024);
const amountId = useId();
const busy = ref(false);
const error = ref("");
const imported = ref(false);
const pasteText = computed(() =>
  serverPasteText(
    {
      ...form,
      memory_mb: Math.round(Number(memoryGB.value) * 1024),
    },
    amount.value,
  ),
);
function applyRecognition(result: RecognizedServer) {
  if (result.fields.addresses)
    result.fields.addresses = result.fields.addresses.map((address) => ({
      ...address,
      label:
        form.addresses.find((existing) => existing.value === address.value)
          ?.label ?? address.label,
    }));
  Object.assign(form, result.fields);
  if (result.fields.memory_mb !== undefined)
    memoryGB.value = result.fields.memory_mb / 1024;
  Object.assign(form.billing, result.billing);
  if (result.billing.amount_minor !== undefined)
    amount.value = amountText(
      result.billing.amount_minor,
      form.billing.currency,
    );
  const notes = result.extras
    .map((item) => `${item.label}：${item.value}`)
    .join("\n");
  if (notes && !form.notes.includes(notes))
    form.notes = [form.notes.trim(), notes].filter(Boolean).join("\n");
  imported.value = true;
}
watch(
  () => form.billing.period,
  (value) => {
    if (value === "free") amount.value = "0";
  },
);

async function submit() {
  busy.value = true;
  error.value = "";
  try {
    const {
      name,
      provider,
      region,
      purpose,
      os,
      cpu,
      disk_gb,
      notes,
      status,
      ssh_host,
      ssh_port,
      ssh_user,
      addresses,
      billing,
    } = form;
    const input: ServerInput = {
      name,
      provider,
      region,
      purpose,
      os,
      cpu: Number(cpu),
      memory_mb: Math.round(Number(memoryGB.value) * 1024),
      disk_gb: Number(disk_gb),
      notes,
      status,
      ssh_host: ssh_host.trim(),
      ssh_port,
      ssh_user,
      addresses,
      tags: [
        ...new Set(
          tags.value
            .split(/[,，]/)
            .map((t) => t.trim())
            .filter(Boolean),
        ),
      ],
      billing: {
        ...billing,
        amount_minor: parseAmount(amount.value, billing.currency),
      },
    };
    const saved = await request<Server>(
      props.server ? `/servers/${props.server.id}` : "/servers",
      props.server ? "PUT" : "POST",
      input,
    );
    emit("saved", saved);
  } catch (err) {
    error.value = message(err);
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <form @submit.prevent="submit" class="form-body server-form">
    <ServerPasteImport :current-text="pasteText" @apply="applyRecognition" />
    <p v-if="imported" class="import-result" role="status">
      已填入识别信息，请核对后保存。<span v-if="form.billing.expires_on"
        >实际到期日：{{ form.billing.expires_on }}。</span
      >请核对费用、付款周期和付款日期。
    </p>
    <div class="form-section">
      <div class="field-grid">
        <label
          >服务器名称 <span class="required">*</span
          ><input
            v-model="form.name"
            required
            maxlength="120"
            placeholder="例如：新加坡应用节点"
            autofocus
        /></label>
        <label
          >IP / 主机名<input
            v-model="form.ssh_host"
            placeholder="例如：203.0.113.10"
            autocomplete="off"
            spellcheck="false"
        /></label>
        <label
          >服务商<input
            v-model="form.provider"
            maxlength="200"
            placeholder="例如：Hetzner"
        /></label>
        <label
          >地区<input
            v-model="form.region"
            maxlength="200"
            placeholder="例如：新加坡"
        /></label>
        <label>用途<input v-model="form.purpose" maxlength="200" placeholder="例如：Web / 数据库" /></label>
        <label>操作系统<input v-model="form.os" maxlength="200" placeholder="例如：Debian 13" /></label>
      </div>
    </div>
    <div class="form-section billing-fields">
      <h3>费用与续费</h3>
      <div class="field-grid">
        <div class="amount-field">
          <label :for="amountId">{{
            form.billing.period === "usage" ? "预计月费用" : "每账期金额"
          }}</label>
          <div class="amount-input">
            <input
              :id="amountId"
              v-model="amount"
              inputmode="decimal"
              required
              :disabled="form.billing.period === 'free'"
            /><select v-model="form.billing.currency" aria-label="币种">
              <option
                v-for="(_, currency) in currencies"
                :key="currency"
                :value="currency"
              >
                {{ currency }}
              </option>
            </select>
          </div>
        </div>
        <label
          >付款周期<select v-model="form.billing.period" required>
            <option disabled value="">请选择付款周期</option>
            <option v-for="(period, key) in periods" :key="key" :value="key">
              {{ period.label }}
            </option>
          </select></label
        >
        <label
          >下次付款日<input
            v-model="form.billing.due_on"
            type="date"
            min="2000-01-01"
            max="2200-12-31"
        /></label>
        <label>实际到期日<input v-model="form.billing.expires_on" type="date" min="2000-01-01" max="2200-12-31" /></label>
      </div>
      <div class="billing-options"><label class="check-field"
          ><input
            v-model="form.billing.auto_renew"
            type="checkbox"
          />已开启自动续费</label
        >
        <span>付款日与服务商到期日分别记录</span>
      </div>
    </div>
    <details class="advanced-fields" :open="!!props.server || imported">
      <summary>
        <span>更多信息<small>SSH、硬件、标签和备注</small></span
        ><ChevronDown :size="17" />
      </summary>
      <div class="advanced-content">
        <div class="form-section">
          <h3>连接设置</h3>
          <div class="field-grid">
            <label
              >SSH 用户<input
                v-model="form.ssh_user"
                maxlength="64"
                placeholder="root" /></label
            ><label
              >SSH 端口<input
                v-model.number="form.ssh_port"
                type="number"
                min="1"
                max="65535"
                required
            /></label>
          </div>
          <div class="section-row spaced">
            <h3>其他 IP 地址</h3>
            <button
              type="button"
              class="text-button"
              @click="form.addresses.push({ label: '公网', value: '' })"
            >
              <Plus :size="14" />添加地址
            </button>
          </div>
          <div
            v-for="(address, index) in form.addresses"
            :key="index"
            class="address-row"
          >
            <input
              v-model="address.label"
              placeholder="地址标签"
              aria-label="地址标签"
              maxlength="40"
            /><input
              v-model="address.value"
              placeholder="IPv4 或 IPv6"
              aria-label="IP 地址"
              required
            /><button
              type="button"
              class="icon-button"
              aria-label="删除地址"
              @click="form.addresses.splice(index, 1)"
            >
              <Trash2 :size="16" />
            </button>
          </div>
        </div>
        <div class="form-section">
          <h3>硬件与标签</h3>
          <div class="field-grid three hardware-fields">
            <label
              >CPU（核）<input
                v-model.number="form.cpu"
                type="number"
                min="0"
                max="1024" /></label
            ><label
              >内存（GB）<input
                v-model.number="memoryGB"
                type="number"
                min="0"
                step="any" /></label
            ><label
              >硬盘（GB）<input
                v-model.number="form.disk_gb"
                type="number"
                min="0"
            /></label>
          </div>
          <div class="field-grid spaced">
            <label
              >标签<input
                v-model="tags"
                placeholder="用逗号分隔，如 docker, production" /></label
            ><label
              >资产状态<select v-model="form.status">
                <option value="active">使用中</option>
                <option value="archived">已归档</option>
              </select></label
            >
          </div>
        </div>
        <label
          >备注<textarea
            v-model="form.notes"
            rows="3"
            maxlength="10000"
            placeholder="控制台地址、用途或运维记录"
          ></textarea>
        </label>
      </div>
    </details>
    <p v-if="error" class="error-box" role="alert">{{ error }}</p>
    <footer class="form-footer">
      <button
        type="button"
        class="button secondary"
        :disabled="busy"
        @click="emit('cancel')"
      >
        取消</button
      ><button class="button primary" :disabled="busy">
        {{ busy ? "正在保存…" : "保存服务器" }}
      </button>
    </footer>
  </form>
</template>

<style scoped>
.server-form { padding-block: 16px; }
.server-form > .form-section:not(.billing-fields) {
  margin-bottom: 12px;
  padding-bottom: 12px;
}
.server-form .billing-fields { padding-bottom: 12px; }
.server-form .field-grid { gap: 10px 16px; }
.server-form label > input:not([type="checkbox"]),
.server-form label > select {
  margin-top: 4px;
  min-height: 32px;
  padding-block: 6px;
}
.server-form .amount-input { margin-top: 4px; }
.server-form .amount-input input {
  font-size: 13px;
  min-height: 30px;
  padding-block: 6px;
}
.server-form .billing-options .check-field { min-height: 30px; }
.billing-options {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px 16px;
  flex-wrap: wrap;
  margin-top: 8px;
}
.billing-options > span {
  color: var(--muted);
  font-size: 11px;
}
.hardware-fields { margin-top: 0; }
@media (max-width: 600px) {
  .server-form label > input:not([type="checkbox"]),
  .server-form label > select { min-height: 36px; padding-block: 8px; }
  .server-form .amount-input input { min-height: 34px; padding-block: 8px; }
  .server-form .field-grid { gap: 12px; }
}
.import-result {
  margin: 0 0 18px;
  padding: 10px 12px;
  border-radius: 6px;
  background: #f0f6f2;
  color: #638474;
  font-size: 12px;
  line-height: 1.8;
}
</style>
