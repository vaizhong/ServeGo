<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import { ChevronLeft, ChevronRight } from "@lucide/vue";
const props = withDefaults(
  defineProps<{ page: number; total: number; pageSize?: number }>(),
  { pageSize: 10 },
);
const emit = defineEmits<{ "update:page": [page: number] }>();
const footer = ref<HTMLElement>();
const pages = computed(() =>
  Math.max(1, Math.ceil(props.total / props.pageSize)),
);
async function changePage(page: number) {
  emit("update:page", page);
  await nextTick();
  footer.value?.closest("section")?.scrollIntoView({ block: "start", behavior: "auto" });
}
</script>
<template>
  <footer ref="footer" class="record-footer">
    <div class="record-footer-summary">
      <slot>共 {{ total }} 条</slot>
    </div>
    <nav v-if="pages > 1" aria-label="记录分页" class="record-pagination">
      <button
        type="button"
        class="icon-button"
        aria-label="上一页"
        :disabled="page === 1"
        @click="changePage(page - 1)"
      >
        <ChevronLeft :size="17" /></button
      ><span>{{ page }} / {{ pages }}</span
      ><button
        type="button"
        class="icon-button"
        aria-label="下一页"
        :disabled="page === pages"
        @click="changePage(page + 1)"
      >
        <ChevronRight :size="17" />
      </button>
    </nav>
  </footer>
</template>
<style scoped>
.record-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 16px;
  border-top: 1px solid #edf0f4;
  font-size: 12px;
  color: #7d899b;
}
.record-footer-summary {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px 18px;
  min-width: 0;
}
.record-pagination {
  display: flex;
  align-items: center;
  gap: 8px;
}
.record-pagination span {
  min-width: 35px;
  text-align: center;
  font-size: 11px;
}
.record-pagination button:disabled {
  cursor: default;
  opacity: 0.35;
}
@media (max-width: 700px) {
  .record-footer {
    padding: 8px 14px;
  }
}
</style>
