<script setup lang="ts">
import { computed, nextTick, ref, useId, useTemplateRef } from "vue";
import { ArrowDownToLine, ChevronRight, ClipboardPaste, X } from "@lucide/vue";
import {
  editableAssetText,
  recognizeServer,
  type RecognizedServer,
} from "../serverRecognition";
import { message } from "../api";
import { money, periods } from "../format";

const props = defineProps<{ currentText: string }>();
const emit = defineEmits<{ apply: [result: RecognizedServer] }>();
const open = ref(false);
const source = ref("");
const result = ref<RecognizedServer>();
const error = ref("");
const inputId = useId();
const input = useTemplateRef("input");
const recalled = ref(false);
const hasChanges = computed(() =>
  open.value && !!source.value.trim() && source.value !== props.currentText,
);
defineExpose({ hasChanges });
async function show() {
  source.value = props.currentText;
  recalled.value = source.value !== "";
  result.value = undefined;
  error.value = "";
  open.value = true;
  await nextTick();
  input.value?.focus();
  input.value?.select();
}
const preview = computed(() => {
  if (!result.value) return [];
  const { fields, billing } = result.value;
  return [
    ["名称", fields.name],
    ["服务商", fields.provider],
    ["地区", fields.region],
    ["连接地址", fields.ssh_host],
    [
      "其他地址",
      fields.addresses
        ?.filter((address) => address.value !== fields.ssh_host)
        .map((address) => address.value)
        .join(" · "),
    ],
    [
      "配置",
      [
        fields.cpu && `${fields.cpu} 核`,
        fields.memory_mb && `${fields.memory_mb / 1024} GB 内存`,
        fields.disk_gb && `${fields.disk_gb} GB 硬盘`,
      ]
        .filter(Boolean)
        .join(" · "),
    ],
    ["系统", fields.os],
    ["SSH 用户", fields.ssh_user],
    ["SSH 端口", fields.ssh_port],
    [
      "账期金额",
      billing.amount_minor !== undefined && billing.currency
        ? money(billing.amount_minor, billing.currency) + " " + billing.currency
        : undefined,
    ],
    [
      "付款周期",
      billing.period === ""
        ? "待确认"
        : billing.period
          ? periods[billing.period].label
          : undefined,
    ],
    ["下次付款日", billing.due_on],
    ["实际到期日", billing.expires_on],
    [
      "自动续费",
      billing.auto_renew === undefined
        ? undefined
        : billing.auto_renew
          ? "已开启"
          : "已关闭",
    ],
  ].filter(([, value]) => value !== undefined && value !== "");
});
function close() {
  open.value = false;
  source.value = "";
  result.value = undefined;
  error.value = "";
}
function recognize() {
  error.value = "";
  try {
    const recognized = recognizeServer(source.value);
    if (
      !Object.keys(recognized.fields).length &&
      !Object.keys(recognized.billing).length &&
      !recognized.extras.length
    )
      throw new Error("没有识别到可填写信息，请检查是否包含名称、IP 或配置。");
    result.value = recognized;
    source.value = editableAssetText(source.value);
  } catch (err) {
    error.value = message(err);
  }
}
function apply() {
  if (!result.value) return;
  emit("apply", result.value);
  close();
}
</script>

<template>
  <section class="paste-import">
    <button v-if="!open" type="button" class="paste-entry" @click="show">
      <ClipboardPaste :size="17" /><span
        ><strong>粘贴识别</strong><small>复制控制台信息，快速填表</small></span
      ><ChevronRight :size="15" class="paste-entry-arrow" />
    </button>
    <template v-else>
      <div class="paste-heading">
        <h3>粘贴服务器信息</h3>
        <button
          type="button"
          class="icon-button"
          aria-label="关闭粘贴识别"
          @click="close"
        >
          <X :size="16" />
        </button>
      </div>
      <p v-if="recalled" class="paste-help">
        已回显当前表单信息，可直接修改或替换粘贴。这里不保留原始密码和私钥。
      </p>
      <p v-else class="paste-help">
        一次粘贴一台，仅在本机识别。密码和原文不会写入资产或备注。
      </p>
      <label v-if="!result" class="sr-only" :for="inputId"
        >服务器控制台信息</label
      >
      <textarea
        v-if="!result"
        ref="input"
        :id="inputId"
        v-model="source"
        rows="5"
        maxlength="30000"
        spellcheck="false"
        autocomplete="off"
        placeholder="粘贴名称、地区、IP、配置、到期时间等信息…"
        @input="error = ''"
      />
      <p v-if="error" class="error-box" role="alert">{{ error }}</p>
      <template v-if="result">
        <dl class="paste-preview">
          <template v-for="[label, value] in preview" :key="label"
            ><dt>{{ label }}</dt>
            <dd>{{ value }}</dd></template
          >
        </dl>
        <details v-if="result.extras.length" class="paste-extras">
          <summary>
            补充信息 · {{ result.extras.length }} 项（填入备注）
          </summary>
          <dl class="paste-preview">
            <template v-for="item in result.extras" :key="item.label"
              ><dt>{{ item.label }}</dt>
              <dd>{{ item.value }}</dd></template
            >
          </dl>
        </details>
        <p v-for="notice in result.notices" :key="notice" class="paste-notice">
          {{ notice }}
        </p>
        <p v-if="result.containsCredentials" class="paste-notice">
          密码和私钥不会导入。保存服务器后可在详情中单独加密保管。
        </p>
        <p class="paste-help">请核对识别结果；未明确的项目会提示确认。</p>
      </template>
      <div class="paste-actions">
        <button
          v-if="result"
          type="button"
          class="text-button"
          @click="result = undefined"
        >
          返回编辑
        </button>
        <button v-else type="button" class="text-button" @click="close">
          取消
        </button>
        <button
          v-if="result"
          type="button"
          class="button primary"
          @click="apply"
        >
          <ArrowDownToLine :size="15" />填入表单
        </button>
        <button
          v-else
          type="button"
          class="button primary"
          :disabled="!source.trim()"
          @click="recognize"
        >
          识别信息
        </button>
      </div>
    </template>
  </section>
</template>

<style scoped>
.paste-import {
  margin-bottom: 14px;
  border: 1px solid #e8edf3;
  border-radius: 8px;
  background: #fafbfd;
  padding: 12px 14px;
}
.paste-entry {
  display: flex;
  align-items: center;
  gap: 10px;
  border: 0;
  padding: 0;
  background: none;
  color: #5276a6;
  text-align: left;
  width: 100%;
}
.paste-entry span {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 14px;
}
.paste-entry-arrow { margin-left: auto; flex: none; }
.paste-entry strong,
.paste-heading h3 {
  font-size: 12px;
}
.paste-entry small {
  font-size: 11px;
  color: #8d99aa;
}
.paste-heading,
.paste-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.paste-heading h3 {
  color: #637287;
}
.paste-help,
.paste-notice {
  margin: 8px 0 12px;
  font-size: 12px;
  line-height: 1.8;
  color: #8d99aa;
}
.paste-extras {
  border-block: 1px solid #e8edf3;
  padding-block: 10px;
  margin-block: 12px;
  color: #78869a;
  font-size: 12px;
}
.paste-extras summary {
  cursor: pointer;
}
.paste-notice {
  color: #a47544;
}
textarea {
  width: 100%;
  border: 1px solid #e3e8ef;
  border-radius: 6px;
  background: white;
  padding: 10px 11px;
  color: #48566c;
  font-size: 12px;
  resize: vertical;
  line-height: 1.8;
}
.paste-preview {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  gap: 10px 16px;
  margin: 16px 0;
  font-size: 12px;
}
.paste-preview dt {
  color: #8d99aa;
}
.paste-preview dd {
  margin: 0;
  color: #48566c;
  overflow-wrap: anywhere;
}
.paste-actions {
  justify-content: flex-end;
  margin-top: 12px;
}
.paste-actions .button {
  padding: 8px 12px;
  font-size: 12px;
}
.error-box {
  margin-top: 12px;
}
</style>
