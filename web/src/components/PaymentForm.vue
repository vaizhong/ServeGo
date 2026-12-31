<script setup lang="ts">
import FormModal from "./FormModal.vue";
import { computed, reactive, ref, watch } from "vue";
import { AlertTriangle, RefreshCw } from "@lucide/vue";
import type { Payment, Server } from "../models";
import { ApiError, message, request } from "../api";
import { money, periods, providerRegion, today } from "../format";
import { matchingPayments, paymentAmount, paymentDraft, refreshDraft } from "../paymentDraft";
import PaymentSchedule from "./PaymentSchedule.vue";

const props = defineProps<{
  server: Server;
  payments: Payment[];
  timezone: string;
  refreshing: boolean;
  refreshError: string;
}>();
const emit = defineEmits<{ saved: []; cancel: []; refresh: [] }>();
const serviceDate = today(props.timezone);
const form = reactive(paymentDraft(props.server.billing, serviceDate));
const busy = ref(false);
const error = ref("");
const reviewRequired = ref("");
const reviewNote = ref("");
const confirmed = ref(false);
const billing = computed(() => props.server.billing);
function hasChanges() {
  return JSON.stringify(form) !== JSON.stringify(paymentDraft(billing.value, serviceDate));
}
const history = computed(() => props.payments.filter((p) => p.server_id === props.server.id));
const latest = computed(() => history.value[0]);
const matches = computed(() =>
  matchingPayments(history.value, form.paid_on, form.amount, billing.value.currency),
);
watch([() => form.amount, () => form.paid_on, history], () => {
  confirmed.value = false;
  error.value = "";
});
watch(billing, (next, previous) => {
  refreshDraft(form, previous, next);
  reviewRequired.value = "";
  reviewNote.value = next.currency === previous.currency
    ? "已重新载入账期和付款记录，请核对日期后再保存。"
    : "账期币种已更改，请按新币种重新填写实付金额。";
});

async function submit() {
  if (busy.value || reviewRequired.value || (matches.value && !confirmed.value)) return;
  busy.value = true;
  error.value = "";
  reviewNote.value = "";
  try {
    await request(`/servers/${props.server.id}/payments`, "POST", {
      amount_minor: paymentAmount(form.amount, billing.value.currency),
      currency: billing.value.currency,
      paid_on: form.paid_on,
      next_due_on: form.next_due_on,
      expires_on: form.expires_on,
      note: form.note,
      expected_billing: billing.value,
      confirmed_matches: matches.value,
    });
    emit("saved");
  } catch (err) {
    if (err instanceof ApiError && err.status === 409) {
      reviewRequired.value = "账期或付款记录已变化，本次未写入。请重新载入后核对。";
    } else if (err instanceof TypeError) {
      reviewRequired.value = "未收到保存结果。请重新载入，核对这笔付款是否已登记。";
    } else error.value = message(err);
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <FormModal v-slot="{ cancel }" class="payment-dialog" title="登记付款"
    :subtitle="[server.name, providerRegion(server)].filter(Boolean).join(' · ')"
    :busy="busy" :has-changes="hasChanges" @cancel="emit('cancel')">
    <form class="form-body payment-form" @submit.prevent="submit">
      <div class="payment-reference">
        <div>
          <span>当前账期</span>
          <strong v-if="billing.period === 'free'">免费</strong>
          <strong v-else-if="billing.amount_minor">
            {{ money(billing.amount_minor, billing.currency) }} {{ billing.currency }}
          </strong>
          <strong v-else>费用待补充</strong>
          <small v-if="billing.period !== 'free'">{{ periods[billing.period].label }}{{ billing.auto_renew ? " · 自动续费" : "" }}</small>
        </div>
        <div>
          <span>上次实付</span>
          <template v-if="latest">
            <strong>{{ money(latest.amount_minor, latest.currency) }} {{ latest.currency }}</strong>
            <time :datetime="latest.paid_on">{{ latest.paid_on }}</time>
          </template>
          <small v-else>暂无付款记录</small>
        </div>
      </div>
      <p v-if="billing.period === 'usage'" class="usage-note">按量计费的月预算仅供参考，请按账单填写实付金额。</p>
      <p v-else-if="billing.period === 'free'" class="usage-note">免费资产只需登记实际发生的额外费用。</p>
      <p v-if="reviewNote" class="review-note" role="status">{{ reviewNote }}</p>
      <div class="field-grid">
        <label>实际付款（{{ billing.currency }}）
          <input v-model="form.amount" inputmode="decimal" required autofocus placeholder="填写实际支付金额" />
        </label>
        <label>付款日期
          <input v-model="form.paid_on" type="date" required min="2000-01-01" max="2200-12-31" />
        </label>
      </div>
      <div v-if="matches" class="review-warning">
        <p role="status"><AlertTriangle :size="15" />这台服务器当天已有 {{ matches }} 笔同币种、同金额的付款。</p>
        <label><input type="checkbox" v-model="confirmed" required />已核对，这是另一笔付款</label>
      </div>
      <PaymentSchedule v-model:due="form.next_due_on" v-model:expiry="form.expires_on"
        :billing="billing" :today="serviceDate" />
      <label class="payment-note-field">付款备注 <small>选填</small>
        <input v-model="form.note" maxlength="2000" placeholder="例如：年付续费、优惠信息" />
      </label>
      <p v-if="reviewRequired" class="error-box" role="alert">
        {{ refreshError ? "重新载入失败，" + refreshError : reviewRequired }}
      </p>
      <p v-else-if="error" class="error-box" role="alert">{{ error }}</p>
      <footer class="form-footer">
        <button type="button" class="button secondary" :disabled="busy" @click="cancel">取消</button>
        <button v-if="reviewRequired" type="button" class="button primary" :disabled="refreshing" @click="emit('refresh')">
          <RefreshCw :size="14" />{{ refreshing ? '正在载入…' : '重新载入账期' }}
        </button>
        <button v-else class="button primary" :disabled="busy || (matches > 0 && !confirmed)">{{ busy ? '正在保存…' : '保存付款记录' }}</button>
      </footer>
    </form>
  </FormModal>
</template>

<style scoped>
.payment-reference {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  background: #f4f8f8;
  padding: 12px 14px;
  border-radius: 7px;
  margin-bottom: 17px;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  color: var(--muted);
}
.payment-reference > div + div { padding-left: 14px; border-left: 1px solid #dbe6e4; }
.payment-reference strong { display: block; color: #233d46; font-size: 15px; margin: 4px 0; overflow-wrap: anywhere; }
.payment-reference small, .payment-reference time { display: block; font-size: 11px; }
.payment-reference span + small { margin-top: 6px; }
.usage-note, .review-note { margin: -5px 0 14px; font-size: 12px; color: var(--muted); line-height: 1.65; }
.review-note { color: var(--accent-strong); }
.review-warning { margin-top: 12px; background: #fdf5e9; color: #76420c; padding: 10px 12px; font-size: 12px; border-radius: 6px; line-height: 1.65; }
.review-warning p, .review-warning label { display: flex; align-items: flex-start; gap: 7px; color: inherit; }
.review-warning svg { flex: none; margin-top: 2px; }
.review-warning label { cursor: pointer; margin-top: 7px; align-items: center; font-weight: 550; }
.review-warning input { margin: 0; }
.payment-note-field small { font-size: 12px; color: var(--muted); margin-left: 5px; }
.payment-form .error-box { margin: 16px 0 0; }
.payment-form .form-footer { margin-top: 16px; padding-top: 14px; border-top: 1px solid #edf0f4; }
@media (max-width: 420px) {
  .payment-reference { padding: 11px; gap: 10px; }
  .payment-reference > div + div { padding-left: 10px; }
  .payment-reference strong { font-size: 14px; }
  .payment-form :deep(input[type="date"]) { padding-inline: 5px; }
}
</style>
