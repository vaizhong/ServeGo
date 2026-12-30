<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { CalendarArrowDown, Download } from "@lucide/vue";
import type { RenewalEvent } from "../models";
import { downloadFile } from "../download";
import { today } from "../format";
import { renewalCalendar } from "../renewalCalendar";
import { eventsInMonth, monthLabel } from "../renewalSchedule";
import { message } from "../api";
import Modal from "./Modal.vue";

const props = defineProps<{ events: RenewalEvent[]; timezone: string; month: string }>();
const open = ref(false);
const includeNames = ref(true);
const range = ref("all");
const pending = ref(false);
const error = ref("");
watch(() => props.month, () => { open.value = false; });
const selected = computed(() => {
  if (range.value === "month") return eventsInMonth(props.events, props.month);
  if (range.value === "upcoming") return props.events.filter((event) => event.days <= 30);
  return props.events;
});

function show() {
  range.value = props.month ? "month" : "all";
  error.value = "";
  open.value = true;
}

async function download() {
  pending.value = true;
  error.value = "";
  try {
    const date = range.value === "month" ? props.month : today(props.timezone);
    const calendar = await renewalCalendar(selected.value, includeNames.value);
    const file = new Blob([calendar], { type: "text/calendar;charset=utf-8" });
    downloadFile("servego-renewals-" + date + ".ics", file);
    open.value = false;
  } catch (err) {
    error.value = message(err);
  } finally {
    pending.value = false;
  }
}
</script>

<template>
  <button class="button secondary" aria-label="导出日历" title="导出日历" @click="show">
    <CalendarArrowDown :size="16" /><span>导出日历</span>
  </button>
  <Modal v-if="open" title="导出续费日历" @close="open = false">
    <form class="form-body calendar-export" @submit.prevent="download">
      <label>导出范围
        <select v-model="range">
          <option v-if="month" value="month">{{ monthLabel(month) }} · 全月日期</option>
          <option value="all">所有在用服务器的已设日期</option>
          <option value="upcoming">未来 30 天和已逾期日期</option>
        </select>
      </label>
      <label class="include-names"><input v-model="includeNames" type="checkbox" />在日历标题中显示服务器名称</label>
      <p v-if="selected.length">将导出 {{ selected.length }} 个全天提醒，付款和到期在同一天时合并。文件不含实付记录、地址、金额或凭据。</p>
      <p v-else>这个范围内没有已设提醒。实付记录不会导出，请更换范围。</p>
      <p>这是一次性日历快照。修改账期后，已导入的日历不会自动更新。提醒时间由日历应用设置。</p>
      <p v-if="error" class="error-box" role="alert">{{ error }}</p>
      <footer class="form-footer">
        <button class="button secondary" type="button" @click="open = false">取消</button>
        <button class="button primary" :disabled="pending || !selected.length">
          <Download :size="14" />下载 .ics
        </button>
      </footer>
    </form>
  </Modal>
</template>

<style scoped>
.calendar-export p { line-height: 1.75; color: #5e6e82; font-size: 12px; margin-top: 10px; }
.include-names { display: flex; align-items: center; gap: 7px; margin: 15px 0; }
.include-names input { margin: 0; }
</style>
