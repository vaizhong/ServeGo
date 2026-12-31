<script setup lang="ts">
import { ref } from "vue";
import Modal from "./Modal.vue";

const props = defineProps<{
  title: string;
  subtitle?: string;
  wide?: boolean;
  busy: boolean;
  hasChanges: () => boolean;
}>();
const emit = defineEmits<{ cancel: [] }>();
const confirming = ref(false);
function cancel() {
  if (props.busy) return;
  if (props.hasChanges()) confirming.value = true;
  else emit("cancel");
}
</script>

<template>
  <Modal :title="title" :subtitle="subtitle" :wide="wide" :dismiss-on-backdrop="false" @close="cancel">
    <slot :cancel="cancel" />
    <Modal v-if="confirming" title="放弃未保存的更改？" @close="confirming = false">
      <div class="form-body">
        <p>关闭后，本次填写的内容不会保留。</p>
        <div class="form-footer">
          <button class="button secondary" autofocus @click="confirming = false">继续编辑</button>
          <button class="button discard" @click="emit('cancel')">放弃更改</button>
        </div>
      </div>
    </Modal>
  </Modal>
</template>

<style scoped>
p { color: var(--muted); line-height: 1.6; }
.discard { color: #fff; background: #ad392f; }
.discard:hover { background: #963027; }
</style>
