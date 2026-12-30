<script setup lang="ts">
import { computed, ref } from "vue";
import { CalendarArrowDown, Download } from "@lucide/vue";
import type { RenewalEvent } from "../models";
import { downloadFile } from "../download";
import { today } from "../format";
import { renewalCalendar } from "../renewalCalendar";
import { message } from "../api";
import Modal from "./Modal.vue";

const props = defineProps<{ events: RenewalEvent[]; timezone: string }>();
const open = ref(false);
const includeNames = ref(true);
const range = ref("all");
const pending = ref(false);
const error = ref("");
const selected = computed(() => props.events.filter((event) => range.value === "all" || event.days <= 30));

async function download() {
  pending.value = true;
  error.value = "";
  try {
    const calendar = await renewalCalendar(selected.value, includeNames.value);
    const file = new Blob([calendar], { type: "text/calendar;charset=utf-8" });
    downloadFile("servego-renewals-" + today(props.timezone) + ".ics", file);
    open.value = false;
  } catch (err) {
    error.value = message(err);
  } finally {
    pending.value = false;
  }
}
</script>

<template>
  <button class="button secondary" aria-label="导出日历" title="导出日历" @click="open = true">
    <CalendarArrowDown :size="16" /><span>导出日历</span>
  </button>
  <Modal v-if="open" title="导出续费日历" @close="open = false">
    <form class="form-body calendar-export" @submit.prevent="download">
      <label>导出范围
        <select v-model="range">
          <option value="all">所有在用服务器的已设日期</option>
          <option value="upcoming">未来 30 天和已逾期日期</option>
        </select>
      </label>
      <label class="include-names"><input v-model="includeNames" type="checkbox" />在日历标题中显示服务器名称</label>
      <p v-if="selected.length">将导出 {{ selected.length }} 个全天事件，付款和到期在同一天时合并。文件不含地址、金额或凭据字段。</p>
      <p v-else>这个范围内没有日期，请更换范围。</p>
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
