<script setup lang="ts">
import { nextTick, useId } from "vue";

const props = defineProps<{
  modelValue: string;
  label: string;
  items: readonly { id: string; label: string; count?: number }[];
}>();
const emit = defineEmits<{ "update:modelValue": [value: string] }>();
const id = useId();
function navigate(event: KeyboardEvent, index: number) {
  if (event.ctrlKey || event.metaKey || event.altKey) return;
  let next: number;
  if (event.key === "ArrowRight") next = (index + 1) % props.items.length;
  else if (event.key === "ArrowLeft")
    next = (index - 1 + props.items.length) % props.items.length;
  else if (event.key === "Home") next = 0;
  else if (event.key === "End") next = props.items.length - 1;
  else return;
  event.preventDefault();
  const item = props.items[next];
  emit("update:modelValue", item.id);
  void nextTick(() => document.getElementById(`${id}-tab-${item.id}`)?.focus());
}
</script>

<template>
  <div class="section-tabs">
    <div class="section-tab-list" role="tablist" :aria-label="label">
      <button
        v-for="(item, index) in items"
        :id="`${id}-tab-${item.id}`"
        :key="item.id"
        role="tab"
        type="button"
        :aria-selected="modelValue === item.id"
        :aria-controls="`${id}-panel`"
        :tabindex="modelValue === item.id ? 0 : -1"
        :class="{ active: modelValue === item.id }"
        @click="emit('update:modelValue', item.id)"
        @keydown="navigate($event, index)"
      >
        {{ item.label
        }}<small v-if="item.count !== undefined" class="count">{{
          item.count
        }}</small>
      </button>
    </div>
    <section
      :id="`${id}-panel`"
      role="tabpanel"
      :aria-labelledby="`${id}-tab-${modelValue}`"
    >
      <slot />
    </section>
  </div>
</template>

<style scoped>
.section-tab-list {
  display: flex;
  gap: 12px;
  padding: 0;
  margin-bottom: 16px;
  border-bottom: 1px solid #dfe5ee;
  overflow-x: auto;
}
.section-tab-list button {
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  padding: 11px 9px;
  border: 0;
  border-bottom: 2px solid transparent;
  background: transparent;
  color: #78859a;
  font-size: 13px;
  white-space: nowrap;
}
.section-tab-list button:hover {
  color: #48566c;
}
.section-tab-list button.active {
  color: var(--accent-strong);
  border-bottom-color: var(--accent);
  font-weight: 550;
}
.section-tab-list .count {
  color: #8793a6;
  font-size: 10px;
}
@media (max-width: 700px) {
  .section-tab-list {
    gap: 8px;
    margin-bottom: 14px;
  }
  .section-tab-list button {
    padding: 11px 7px;
    font-size: 12px;
    gap: 5px;
  }
}
</style>
