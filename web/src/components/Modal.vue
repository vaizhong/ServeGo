<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useId } from "vue";
import { X } from "@lucide/vue";
withDefaults(defineProps<{
  title: string;
  subtitle?: string;
  wide?: boolean;
  dismissOnBackdrop?: boolean;
}>(), { dismissOnBackdrop: true });
const emit = defineEmits<{ close: [] }>();
const dialog = ref<HTMLDialogElement>();
const titleId = useId();
onMounted(() => dialog.value?.showModal());
onBeforeUnmount(() => dialog.value?.close());
</script>
<template>
  <dialog
    ref="dialog"
    :class="['modal', { wide }]"
    :aria-labelledby="titleId"
    @cancel.prevent="emit('close')"
    @click="
      (event) => {
        if (dismissOnBackdrop && event.target === dialog) emit('close');
      }
    "
  >
    <div class="modal-shell">
      <header class="modal-header">
        <div>
          <h2 :id="titleId">{{ title }}</h2>
          <p v-if="subtitle">{{ subtitle }}</p>
        </div>
        <button
          class="icon-button"
          type="button"
          aria-label="关闭"
          @click="emit('close')"
        >
          <X :size="20" />
        </button>
      </header>
      <slot />
    </div>
  </dialog>
</template>

<style scoped>
.modal-header > div {
  min-width: 0;
}
.modal-header h2 {
  overflow-wrap: anywhere;
  line-height: 1.4;
}
</style>
