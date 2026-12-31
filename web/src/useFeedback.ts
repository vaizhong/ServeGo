import { onBeforeUnmount, ref } from "vue";

export function useFeedback() {
  const notice = ref<{ text: string; failed: boolean }>();
  let timer: ReturnType<typeof setTimeout> | undefined;

  function notify(text: string, failed = false) {
    clearTimeout(timer);
    notice.value = { text, failed };
    timer = setTimeout(() => { notice.value = undefined; }, failed ? 5000 : 3000);
  }

  async function copy(value: string, confirmation = "已复制") {
    try {
      await navigator.clipboard.writeText(value);
      notify(confirmation);
    } catch {
      notify("无法写入剪贴板，请手动选择复制", true);
    }
  }

  onBeforeUnmount(() => clearTimeout(timer));
  return { notice, notify, copy };
}
