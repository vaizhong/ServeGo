<script setup lang="ts">
import { computed, ref } from "vue";
import { Download, FileSpreadsheet, FileUp, ShieldCheck, Upload } from "@lucide/vue";
import { message, request } from "../api";
import { downloadFile } from "../download";
import { today } from "../format";
import { inventoryCsv, maxCsvBytes, parseInventoryCsv, type InventoryIssue, type InventoryRecord } from "../inventoryCsv";
import type { Server } from "../models";
import InventoryPreview from "./InventoryPreview.vue";
import Modal from "./Modal.vue";
import SectionTabs from "./SectionTabs.vue";

const props = defineProps<{ filtered: Server[]; total: number; timezone: string }>();
const emit = defineEmits<{ close: []; imported: [count: number, archived: boolean] }>();
const tabs = [{ id: "import", label: "导入 CSV" }, { id: "export", label: "导出 CSV" }];
const tab = ref("import");
const fileInput = ref<HTMLInputElement>();
const fileName = ref("");
const records = ref<InventoryRecord[]>([]);
const issues = ref<InventoryIssue[]>([]);
const busy = ref<"preview" | "commit" | "">("");
const error = ref("");
const dragging = ref(false);
const ready = computed(() => records.value.length && !issues.value.length && !error.value && !busy.value);

function saveCsv(template: boolean) {
  const csv = inventoryCsv(template ? [] : props.filtered);
  const name = template ? "servego-template.csv" : "servego-assets-" + today(props.timezone) + ".csv";
  downloadFile(name, new Blob([csv], { type: "text/csv;charset=utf-8" }));
}

async function checkRows(commit: boolean) {
  const result = await request<{ issues: { index: number; message: string }[]; imported: number }>(
    "/servers/import", "POST", { rows: records.value.map((record) => record.data), commit },
  );
  issues.value = result.issues.map((issue) => ({
    line: records.value[issue.index].line,
    message: issue.message,
  }));
  if (result.imported)
    emit("imported", result.imported, records.value.some((record) => record.data.status === "archived"));
}

async function chooseFiles(files: FileList | null) {
  dragging.value = false;
  if (!files?.length || busy.value) return;
  const file = files[0];
  const count = files.length;
  if (fileInput.value) fileInput.value.value = "";
  busy.value = "preview";
  fileName.value = file.name;
  error.value = "";
  issues.value = [];
  records.value = [];
  try {
    if (count !== 1 || !file.name.toLowerCase().endsWith(".csv")) throw new Error("请选择一个 .csv 文件");
    if (file.size > maxCsvBytes) throw new Error("文件超过 512 KiB，请拆分后导入");
    const bytes = await file.arrayBuffer();
    let text: string;
    try {
      text = new TextDecoder("utf-8", { fatal: true }).decode(bytes);
    } catch {
      throw new Error("文件编码不正确，请另存为 UTF-8 CSV 后重试");
    }
    const parsed = parseInventoryCsv(text);
    issues.value = parsed.issues;
    if (!issues.value.length) {
      records.value = parsed.records;
      await checkRows(false);
    }
  } catch (err) {
    error.value = message(err);
  } finally {
    busy.value = "";
  }
}

async function confirmImport() {
  if (!ready.value) return;
  busy.value = "commit";
  try {
    await checkRows(true);
  } catch (err) {
    error.value = message(err);
  } finally {
    busy.value = "";
  }
}
</script>

<template>
  <Modal title="资产表格" wide :dismiss-on-backdrop="false" @close="busy !== 'commit' && emit('close')">
    <div class="transfer">
      <SectionTabs v-model="tab" label="表格操作" :items="tabs">
        <template v-if="tab === 'import'">
          <input ref="fileInput" hidden type="file" accept=".csv,text/csv" aria-label="选择资产 CSV 文件"
            @change="chooseFiles(fileInput?.files ?? null)" />
          <div class="file-heading">
            <strong>{{ fileName || '从现有表格添加服务器' }}</strong>
            <button v-if="fileName" class="text-button" :disabled="!!busy" @click="fileInput?.click()">
              <FileUp :size="14" />重新选择
            </button>
            <button v-else class="text-button" @click="saveCsv(true)">
              <Download :size="14" />下载模板
            </button>
          </div>
          <button v-if="!fileName" :class="['file-area', { dragging }]" @click="fileInput?.click()"
            @dragover.prevent="dragging = true" @dragleave="dragging = false"
            @drop.prevent="chooseFiles($event.dataTransfer?.files ?? null)">
            <FileSpreadsheet :size="28" :stroke-width="1.6" />
            <strong>选择 CSV 文件，或拖放到这里</strong>
            <span>UTF-8 编码 · 每次最多 100 台 · 512 KiB 以内</span>
          </button>
          <div v-if="!fileName" class="instructions">
            <p>名称必填。填写金额时请注明币种和周期，日期使用 YYYY-MM-DD。多个 IP 用分号分隔。</p>
            <p>选择后在浏览器解析，仅将模板字段交给当前 ServeGo 校验。请先移除密码、私钥、备注等额外列。</p>
          </div>
          <p v-else-if="busy === 'preview'" class="checking" role="status">正在检查格式和重复资产…</p>
          <p v-else-if="error" class="error-box" role="alert">{{ error }}</p>
          <div v-else-if="issues.length" class="issues" role="alert">
            <strong>请修正 {{ issues.length }} 行后重新选择文件，本次未写入资产。</strong>
            <ul>
              <li v-for="issue in issues" :key="issue.line">
                <span>第 {{ issue.line }} 行</span>{{ issue.message }}
              </li>
            </ul>
          </div>
          <InventoryPreview v-else-if="records.length" :records="records" />
        </template>
        <template v-else>
          <div class="export-range">
            <FileSpreadsheet :size="27" />
            <div>
              <h3>导出当前筛选的 {{ filtered.length }} 台服务器</h3>
              <p>共 {{ total }} 台，包含所有匹配页。可返回资产页调整筛选条件。</p>
            </div>
          </div>
          <div class="instructions">
            <p>CSV 按明文保存名称、IP、SSH 主机和端口、硬件、用途、标签、状态及账期。请妥善保管文件。</p>
            <p>不含 SSH 用户名、地址标签、备注、凭据、付款记录或系统设置。迁移完整数据请使用「系统设置 → 数据备份」。</p>
          </div>
        </template>
      </SectionTabs>
      <footer class="transfer-footer">
        <span><ShieldCheck :size="15" />{{ tab === "import" ? "仅新增，不覆盖已有资产" : "在浏览器中生成文件" }}</span>
        <button class="button secondary" :disabled="busy === 'commit'" @click="emit('close')">取消</button>
        <button v-if="tab === 'import'" class="button primary" :disabled="!ready" @click="confirmImport">
          <Upload :size="14" />{{ busy === 'commit' ? '正在写入…' : ready ? '确认导入 ' + records.length + ' 台' : '确认导入' }}
        </button>
        <button v-else class="button primary" :disabled="!filtered.length || !!busy" @click="saveCsv(false)">
          <Download :size="14" />下载 CSV
        </button>
      </footer>
    </div>
  </Modal>
</template>

<style scoped>
.transfer { padding: 4px 22px 18px; font-size: 13px; }
.file-heading, .transfer-footer, .export-range {
  display: flex; align-items: center; gap: 12px;
}
.file-heading { justify-content: space-between; margin: 18px 0 14px; }
.file-heading strong { overflow-wrap: anywhere; }
.file-heading button { display: inline-flex; align-items: center; gap: 5px; flex: none; }
.file-area {
  display: grid; justify-items: center; width: 100%; gap: 9px; padding: 32px 10px;
  border: 1px dashed #afc3d5; border-radius: 9px; background: #f7fafc; color: var(--accent-strong);
}
.file-area:hover, .file-area.dragging { border-color: var(--accent-strong); background: #edf4fa; }
.file-area > * { pointer-events: none; }
.file-area span, .instructions, .checking, .export-range p {
  color: #596a80; font-size: 12px; line-height: 1.75;
}
.instructions { display: grid; gap: 5px; margin: 15px 0; }
.issues { padding: 14px; background: #fff5f1; color: #9a4538; border-radius: 7px; line-height: 1.7; }
.issues ul { max-height: 32dvh; overflow: auto; padding: 0; margin: 8px 0 0; list-style: none; }
.issues li { display: flex; gap: 12px; padding: 3px 0; }
.issues li span { flex: none; min-width: 54px; }
.export-range { padding: 18px; background: #f3f7fb; color: var(--accent-strong); border-radius: 8px; }
.export-range svg { flex: none; }
.export-range p { margin-top: 5px; }
.transfer-footer { padding-top: 15px; border-top: 1px solid var(--line); margin-top: 18px; justify-content: flex-end; gap: 8px; }
.transfer-footer span { display: inline-flex; gap: 6px; align-items: center; margin-right: auto; font-size: 12px; color: #5c716c; }
@media (max-width: 540px) {
  .transfer { padding: 4px 15px 16px; }
  .transfer-footer { flex-wrap: wrap; }
  .transfer-footer span { width: 100%; margin-bottom: 4px; }
  .file-area { padding: 22px 6px; }
}
</style>
