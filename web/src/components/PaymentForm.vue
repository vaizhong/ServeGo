<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { ArrowRight } from "@lucide/vue";
import type { Server } from "../models";
import { message, request } from "../api";
import { money, parseAmount, periods, today } from "../format";
import { nextRenewalDates, paymentDraft } from "../paymentDraft";

const props = defineProps<{ server: Server; timezone: string }>();
const emit = defineEmits<{ saved: []; cancel: [] }>();
const form = reactive(paymentDraft(props.server.billing, today(props.timezone)));
const busy = ref(false);
const error = ref("");
const canAdvance = computed(() =>
  !["usage", "free"].includes(props.server.billing.period) &&
  !!(props.server.billing.due_on || props.server.billing.expires_on),
);
function advanceDates() {
  Object.assign(form, nextRenewalDates(props.server.billing));
  error.value = "";
}
async function submit() {
  busy.value = true;
  error.value = "";
  try {
    await request(`/servers/${props.server.id}/payments`, "POST", {
      amount_minor: parseAmount(form.amount, props.server.billing.currency),
      currency: props.server.billing.currency,
      paid_on: form.paid_on,
      next_due_on: form.next_due_on,
      expires_on: form.expires_on,
      note: form.note,
    });
    emit("saved");
  } catch (err) {
    error.value = message(err);
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <form class="form-body payment-form" @submit.prevent="submit">
    <div class="payment-reference">
      <span>当前账期</span>
      <span v-if="server.billing.period === 'free'">免费</span>
      <span v-else-if="server.billing.amount_minor">
        {{ money(server.billing.amount_minor, server.billing.currency) }}
        <small>{{ server.billing.currency }} · {{ periods[server.billing.period].label }}</small>
      </span>
      <span v-else>费用待补充</span>
    </div>
    <p v-if="server.billing.period === 'usage'" class="usage-note">按量计费的月预算仅供参考，请按账单填写实付金额。</p>
    <div class="field-grid">
      <label>实际付款（{{ server.billing.currency }}）
        <input v-model="form.amount" inputmode="decimal" required autofocus placeholder="填写实际支付金额" />
      </label>
      <label>付款日期
        <input v-model="form.paid_on" type="date" required min="2000-01-01" max="2200-12-31" />
      </label>
    </div>
    <div class="payment-date-heading">
      <h3>更新日期</h3>
      <button v-if="canAdvance" type="button" class="text-button" :disabled="busy" @click="advanceDates">
        顺延一个账期<ArrowRight :size="13" />
      </button>
    </div>
    <div class="field-grid">
      <label>下次付款日
        <input v-model="form.next_due_on" type="date" min="2000-01-01" max="2200-12-31" />
      </label>
      <label>实际到期日
        <input v-model="form.expires_on" type="date" min="2000-01-01" max="2200-12-31" />
      </label>
    </div>
    <p class="payment-date-hint">不调整时保留原日期；清空日期会移除对应提醒。</p>
    <label class="payment-note-field">付款备注 <small>选填</small>
      <input v-model="form.note" maxlength="2000" placeholder="例如：年付续费、优惠信息" />
    </label>
    <p v-if="error" class="error-box" role="alert">{{ error }}</p>
    <footer class="form-footer">
      <button type="button" class="button secondary" :disabled="busy" @click="emit('cancel')">取消</button>
      <button class="button primary" :disabled="busy">{{ busy ? '正在保存…' : '保存付款记录' }}</button>
    </footer>
  </form>
</template>

<style scoped>
.payment-reference {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 12px;
  margin-bottom: 20px;
  padding-bottom: 14px;
  border-bottom: 1px solid #edf0f4;
  font-size: 13px;
  color: #384b63;
  font-variant-numeric: tabular-nums;
}
.payment-reference > span:first-child { color: #8490a2; font-size: 12px; }
.payment-reference small { font-size: 11px; color: #8490a2; }
.usage-note { margin: -6px 0 16px; font-size: 12px; color: var(--muted); line-height: 1.6; }
.payment-date-heading { display: flex; justify-content: space-between; align-items: center; gap: 12px; margin: 22px 0 12px; }
.payment-date-heading h3 { font-size: 13px; color: #46566c; }
.payment-date-hint { margin-top: 10px; font-size: 11px; line-height: 1.7; color: #8490a2; }
.payment-note-field { margin-top: 18px; }
.payment-note-field > small { color: #9aa5b5; font-size: 11px; margin-left: 4px; }
.payment-form .error-box { margin: 16px 0 0; }
.payment-form .form-footer { padding-top: 16px; border-top: 1px solid #edf0f4; }
</style>
