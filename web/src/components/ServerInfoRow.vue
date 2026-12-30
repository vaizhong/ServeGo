<script setup lang="ts">
defineProps<{ label: string; hint?: string }>();
</script>
<template>
  <div class="information-row">
    <dt>{{ label }}<small v-if="hint" class="information-hint">{{ hint }}</small></dt>
    <dd><slot /></dd>
  </div>
</template>
<style scoped>
.information-row {
  display: grid;
  grid-template-columns: 112px minmax(0, 1fr);
  align-items: baseline;
  gap: 16px;
  padding: 5px 0;
  font-size: 13px;
  line-height: 1.65;
}
dt {
  color: #6b7280;
}
.information-hint {
  display: block;
  margin-top: 2px;
  font-size: 10px;
  color: var(--muted);
  overflow-wrap: anywhere;
  line-height: 1.5;
}
dd {
  margin: 0;
  color: #171c24;
  text-align: right;
  overflow-wrap: anywhere;
  min-width: 0;
  font-variant-numeric: tabular-nums;
}
@media (max-width: 600px) {
  .information-row {
    grid-template-columns: 96px minmax(0, 1fr);
    gap: 12px;
    padding: 5px 0;
    font-size: 13px;
  }
}
</style>
