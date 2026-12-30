<script setup lang="ts">
import { computed } from "vue";
import { Check } from "@lucide/vue";
import { eventNames } from "../format";
import { monthGrid, monthLabel, type CalendarMark } from "../renewalSchedule";

const props = defineProps<{
  month: string;
  today: string;
  items: CalendarMark[];
}>();
const selected = defineModel<string>({ required: true });
const grid = computed(() => monthGrid(props.month, props.items));
const weekdays = ["一", "二", "三", "四", "五", "六", "日"];

function dayLabel(day: (typeof grid.value.days)[number]) {
  if (day.marks.length === 1) {
    const item = day.marks[0];
    return day.date + "，" + eventNames[item.kind] + " " + item.name;
  }
  return day.date + "，" + day.marks.length + " 项" + (day.paid ? "，实付 " + day.paid + " 笔" : "");
}
</script>

<template>
  <div class="month-grid" role="group" :aria-label="monthLabel(month) + '续费日历'">
    <span v-for="day in weekdays" :key="day" class="weekday">{{ day }}</span>
    <span v-for="i in grid.offset" :key="i" aria-hidden="true"></span>
    <template v-for="day in grid.days" :key="day.date">
      <button v-if="day.marks.length" type="button" class="day scheduled"
        :class="day.marks.length > 1 ? 'multiple' : day.marks[0].kind"
        :aria-label="dayLabel(day)"
        :aria-current="day.date === today ? 'date' : undefined"
        :aria-pressed="day.date === selected"
        @click="selected = day.date === selected ? '' : day.date">
        <span>{{ day.number }}</span>
        <small>{{ day.marks.length > 1 ? day.marks.length + ' 项' : eventNames[day.marks[0].kind] }}</small>
        <Check v-if="day.paid && day.marks.length > 1" class="paid-check" :size="12" :stroke-width="3" aria-hidden="true" />
      </button>
      <time v-else class="day" :datetime="day.date" :aria-current="day.date === today ? 'date' : undefined">
        <span>{{ day.number }}</span>
      </time>
    </template>
  </div>
</template>

<style scoped>
.month-grid {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 4px;
  padding: 0 16px 16px;
  font-variant-numeric: tabular-nums;
  text-align: center;
}
.weekday { color: var(--muted); font-size: 12px; padding: 8px 0; }
.day {
  display: flex;
  align-items: center;
  flex-direction: column;
  gap: 4px;
  height: 62px;
  padding: 9px 0 0;
  color: #526370;
  font-size: 14px;
  line-height: 20px;
  border: 1px solid transparent;
  border-radius: 7px;
  background: #f7f9f9;
}
.scheduled { background: var(--accent-soft); color: var(--accent-strong); font-weight: 600; }
.payment { background: #eaf1fb; color: #325f99; }
.expiry { background: #fbf3e5; color: #8d571b; }
.multiple { position: relative; background: #e8eef3; color: #365069; }
.paid { background: #f1edfc; color: #63469a; }
.paid-check { position: absolute; top: 3px; right: 4px; color: #63469a; }
.day small { font-size: 11px; line-height: 15px; white-space: nowrap; }
.scheduled:hover { border-color: currentColor; }
.day[aria-current] span {
  min-width: 23px;
  border-radius: 12px;
  background: var(--accent-strong);
  color: white;
}
.day[aria-pressed="true"] { border-color: currentColor; box-shadow: inset 0 0 0 1px currentColor; }
@media (max-width: 700px) {
  .month-grid { gap: 3px; padding: 0 10px 12px; }
  .day { height: 48px; padding-top: 4px; gap: 1px; font-size: 13px; }
  .day small { font-size: 10px; }
  .paid-check { width: 9px; right: 1px; top: 0; }
}
</style>
