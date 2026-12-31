<script setup lang="ts">
import { computed, useId, useTemplateRef, watch, watchEffect } from "vue";
import { Calculator } from "@lucide/vue";
import { message } from "../api";
import { currencies, money, periods } from "../format";
import type { Billing } from "../models";
import { amountForCurrency, annualBudget, serverAmountMinor } from "../serverBilling";

const billing = defineModel<Billing>({ required: true });
const amount = defineModel<string>("amount", { required: true });
const amountId = useId();
const hintId = useId();
const amountField = useTemplateRef("amountField");
const isFree = computed(() => billing.value.period === "free");
const displayedAmount = computed({
  get: () => isFree.value ? "0" : amount.value,
  set: (value: string) => { amount.value = value; },
});
watch(() => billing.value.currency, (currency) => {
  amount.value = amountForCurrency(amount.value, currency);
});
const estimate = computed(() => {
  try {
    const minor = serverAmountMinor(amount.value, billing.value);
    const annual = billing.value.period && minor ? annualBudget(minor, billing.value.period) : 0;
    return { annual, monthly: Math.round(annual / 12) };
  } catch (error) {
    return { error: message(error) };
  }
});
watchEffect(() => amountField.value?.setCustomValidity(estimate.value.error || ""));
</script>

<template>
  <section class="form-section billing-fields">
    <h3>费用与续费</h3>
    <div class="field-grid">
      <div class="amount-field">
        <label :for="amountId">{{ billing.period === "usage" ? "预计月费用" : "每账期金额" }}</label>
        <div class="amount-input">
          <input :id="amountId" ref="amountField" v-model="displayedAmount"
            :inputmode="currencies[billing.currency] === 0 ? 'numeric' : 'decimal'"
            :disabled="isFree" :aria-describedby="hintId" :aria-invalid="!!estimate.error" placeholder="待补充" />
          <select v-model="billing.currency" aria-label="币种">
            <option v-for="(_, code) in currencies" :key="code" :value="code">{{ code }}</option>
          </select>
        </div>
      </div>
      <label>付款周期
        <select v-model="billing.period" required>
          <option disabled value="">请选择付款周期</option>
          <option v-for="(period, key) in periods" :key="key" :value="key">{{ period.label }}</option>
        </select>
      </label>
      <div :id="hintId" class="budget-estimate" :class="{ invalid: estimate.error }" role="status">
        <span v-if="estimate.error">{{ estimate.error }}</span>
        <span v-else-if="isFree">免费资产不计入付费预算。</span>
        <span v-else-if="!billing.period">选择付款周期后即可估算月均费用。</span>
        <template v-else-if="estimate.annual">
          <Calculator :size="15" aria-hidden="true" />
          <span>{{ billing.period === 'usage' ? '月预算' : '月均' }} <strong>{{ money(estimate.monthly, billing.currency) }}</strong></span>
          <span>预计年费 <strong>{{ money(estimate.annual, billing.currency) }}</strong> {{ billing.currency }}</span>
        </template>
        <span v-else>留空或填 0 将标记为费用待补充。</span>
      </div>
      <label>下次付款日
        <input v-model="billing.due_on" type="date" min="2000-01-01" max="2200-12-31" />
      </label>
      <label>实际到期日
        <input v-model="billing.expires_on" type="date" min="2000-01-01" max="2200-12-31" />
      </label>
    </div>
    <div class="billing-options">
      <label class="check-field"><input v-model="billing.auto_renew" type="checkbox" />已开启自动续费</label>
      <button v-if="billing.due_on && !billing.expires_on" type="button" class="text-button"
        @click="billing.expires_on = billing.due_on">到期日同付款日</button>
      <span v-else>付款日与到期日分别记录</span>
    </div>
  </section>
</template>

<style scoped>
.billing-fields { padding-bottom: 12px; margin-bottom: 0; border-bottom: none; }
.field-grid { gap: 10px 16px; }
.amount-input {
  display: flex;
  border: 1px solid #e3e8ef;
  border-radius: 6px;
  margin-top: 4px;
  background: white;
  overflow: hidden;
}
.amount-input:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px #0c766b18;
}
.amount-input input {
  min-width: 0;
  flex: 1;
  font-size: 13px;
  min-height: 30px;
  padding: 6px 10px;
  border: 0;
  color: #283340;
  width: 100%;
  background: transparent;
}
.amount-input input:focus,
.amount-input select:focus {
  box-shadow: none;
  outline: 0;
}
.amount-input select {
  flex: none;
  width: 74px;
  padding: 0 8px;
  border: 0;
  border-left: 1px solid #edf0f4;
  color: #7c889b;
  background: #fafbfd;
  font-size: 12px;
}
label > input:not([type="checkbox"]), label > select { margin-top: 4px; }
label > input:not([type="checkbox"]), label > select { min-height: 32px; padding-block: 6px; }
.amount-input:has(input[aria-invalid="true"]) { border-color: #ca6854; }
.budget-estimate {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px 12px;
  grid-column: 1 / -1;
  padding: 8px 10px;
  border-radius: 6px;
  background: #f2f8f7;
  color: #496466;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.budget-estimate strong { color: var(--accent-strong); }
.budget-estimate.invalid { color: #a83625; background: #fff3ef; }
.billing-options { display: flex; align-items: center; justify-content: space-between; gap: 4px 12px; flex-wrap: wrap; margin-top: 8px; }
.billing-options .check-field, .billing-options .text-button { min-height: 30px; }
.billing-options .text-button { color: var(--accent-strong); }
.billing-options > span { color: var(--muted); font-size: 11px; }
@media (max-width: 600px) {
  label > input:not([type="checkbox"]), label > select { min-height: 36px; padding: 8px 6px; }
  .amount-input input { min-height: 34px; padding-inline: 6px; }
  .amount-input select { width: 61px; padding-inline: 4px; }
  .field-grid { gap: 12px; }
  .budget-estimate { gap: 4px 8px; }
}
@media (max-width: 380px) {
  .amount-field, .amount-field + label { grid-column: 1 / -1; }
  .budget-estimate svg { display: none; }
}
</style>
