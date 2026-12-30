<script setup lang="ts">
import { computed } from "vue";
import { ArrowRight, CalendarClock, Undo2 } from "@lucide/vue";
import type { Billing } from "../models";
import { nextRenewalDates } from "../paymentDraft";

const props = defineProps<{ billing: Billing; today: string }>();
const due = defineModel<string>("due", { required: true });
const expiry = defineModel<string>("expiry", { required: true });
const changed = computed(() => due.value !== props.billing.due_on || expiry.value !== props.billing.expires_on);
const canAdvance = computed(() =>
  !["usage", "free"].includes(props.billing.period) &&
  !!(props.billing.due_on || props.billing.expires_on),
);
const hint = computed(() => {
  const removed = [];
  if (props.billing.due_on && !due.value) removed.push("付款");
  if (props.billing.expires_on && !expiry.value) removed.push("到期");
  if (removed.length) return "保存后将移除" + removed.join("和") + "提醒。";
  if ([due.value, expiry.value].some((date) => date && date <= props.today))
    return "仍有日期在今天或之前，保存后会继续显示在待办中。";
  if (!due.value && !expiry.value) return "未设置日期，只记录本次实付。";
  return changed.value ? "保存后，提醒和月历将按新日期更新。" : "日期未调整，保存后保留原有提醒。";
});
function advance() {
  const next = nextRenewalDates(props.billing);
  due.value = next.next_due_on;
  expiry.value = next.expires_on;
}
function restore() {
  due.value = props.billing.due_on;
  expiry.value = props.billing.expires_on;
}
</script>

<template>
  <section class="schedule">
    <header>
      <h3>续费日期</h3>
      <button v-if="changed" type="button" class="text-button" @click="restore">
        <Undo2 :size="13" />恢复原日期
      </button>
      <button v-else-if="canAdvance" type="button" class="text-button advance" @click="advance">
        顺延一个账期<ArrowRight :size="13" />
      </button>
    </header>
    <div class="field-grid">
      <div>
        <label>下次付款日
          <input v-model="due" type="date" min="2000-01-01" max="2200-12-31" />
        </label>
        <small v-if="due !== billing.due_on">原日期 {{ billing.due_on || "未设置" }}</small>
      </div>
      <div>
        <label>实际到期日
          <input v-model="expiry" type="date" min="2000-01-01" max="2200-12-31" />
        </label>
        <small v-if="expiry !== billing.expires_on">原日期 {{ billing.expires_on || "未设置" }}</small>
      </div>
    </div>
    <p class="date-hint" aria-live="polite"><CalendarClock :size="14" />{{ hint }}</p>
  </section>
</template>

<style scoped>
.schedule { margin: 16px 0; }
.schedule header { display: flex; justify-content: space-between; align-items: center; gap: 10px; min-height: 32px; margin-bottom: 5px; }
.schedule h3 { font-size: 13px; color: #384b5a; }
.schedule button { min-height: 30px; color: var(--accent-strong); }
.schedule .advance { background: var(--accent-soft); padding: 5px 9px; border-radius: 5px; font-weight: 550; }
.schedule .advance:hover { background: #d6ede7; }
.schedule small { display: block; margin-top: 5px; font-size: 11px; color: var(--muted); font-variant-numeric: tabular-nums; }
.date-hint { display: flex; align-items: flex-start; gap: 6px; margin-top: 10px; font-size: 12px; color: var(--muted); line-height: 1.65; }
.date-hint svg { flex: none; margin-top: 3px; }
</style>
