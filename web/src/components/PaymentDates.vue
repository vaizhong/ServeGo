<script setup lang="ts">
import { computed } from "vue";
import type { Payment } from "../models";
import { paymentDates } from "../paymentPresentation";

const props = defineProps<{ payment: Payment }>();
const dates = computed(() => paymentDates(props.payment));
</script>

<template>
  <div class="payment-dates">
    <span v-for="item in dates" :key="item.label">
      <small>{{ item.label }}</small><time :datetime="item.date">{{ item.date }}</time>
    </span>
    <span v-if="!dates.length" class="dates-empty">未设置</span>
  </div>
</template>

<style scoped>
.payment-dates { font-variant-numeric: tabular-nums; }
.payment-dates > span { display: block; white-space: nowrap; }
.payment-dates > span + span { margin-top: 5px; }
.payment-dates small { font-size: 10px; color: #8a96a7; margin-right: 7px; }
.payment-dates time { font-size: 12px; color: #657187; }
.dates-empty { font-size: 12px; color: #929cac; }
</style>
