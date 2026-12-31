<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  reactive,
  ref,
  watch,
} from "vue";
import { AlertCircle, Check, Copy, Eye, EyeOff, LockKeyhole, Plus, ReceiptText, Trash2, Pencil } from "@lucide/vue";
import { useFeedback } from "../useFeedback";
import { message, request, sensitive } from "../api";
import { money, sshCommand } from "../format";
import type { Credential, Payment, RenewalEvent, Server } from "../models";
import ServerBillingOverview from "./ServerBillingOverview.vue";
import ServerInformation from "./ServerInformation.vue";
import ServerInfoRow from "./ServerInfoRow.vue";
import TablePager from "./TablePager.vue";
import PaymentDates from "./PaymentDates.vue";
const props = defineProps<{
  demo: boolean;
  server: Server;
  events: RenewalEvent[];
  payments: Payment[];
}>();
const emit = defineEmits<{ changed: []; edit: []; pay: [] }>();
const credentials = ref<Credential[]>([]);
const payments = computed(() => props.payments.filter((payment) => payment.server_id === props.server.id));
const error = ref("");
const success = ref("");
const feedback = ref<HTMLParagraphElement>();
const historySection = ref<HTMLElement>();
const busy = ref(false);
const credentialForm = ref(false);
const credentialTitle = ref<HTMLInputElement>();
const credential = reactive({
  id: "",
  title: "",
  kind: "password" as Credential["kind"],
  secret: "",
});
const revealed = ref<Record<string, string>>({});
const timers = new Map<string, ReturnType<typeof setTimeout>>();
const { notice: copyState, copy } = useFeedback();
const recordsLoaded = ref(false);
const recordsLoading = ref(false);
const loadError = ref("");
const paymentPage = ref(1);
const visiblePayments = computed(() =>
  payments.value.slice((paymentPage.value - 1) * 5, paymentPage.value * 5),
);
watch(payments, () => { paymentPage.value = 1; });
async function showSaved(text: string) {
  success.value = text;
  await nextTick();
  feedback.value?.scrollIntoView({ block: "nearest", behavior: "smooth" });
}
defineExpose({ showSaved });
async function load() {
  recordsLoading.value = true;
  loadError.value = "";
  try {
    credentials.value = await request<Credential[]>(`/servers/${props.server.id}/credentials`);
    recordsLoaded.value = true;
  } catch (err) {
    loadError.value = message(err);
  } finally {
    recordsLoading.value = false;
  }
}
onMounted(() => { if (!props.demo) void load(); });
function requestPayment() {
  clearSecrets();
  credentialForm.value = false;
  error.value = "";
  success.value = "";
  emit("pay");
}
function clearSecrets() {
  revealed.value = {};
  credential.secret = "";
  timers.forEach(clearTimeout);
  timers.clear();
}
function visibility() {
  if (document.hidden) clearSecrets();
}
onMounted(() => document.addEventListener("visibilitychange", visibility));
onBeforeUnmount(() => {
  clearSecrets();
  document.removeEventListener("visibilitychange", visibility);
});
async function reveal(c: Credential, toClipboard = false) {
  error.value = "";
  busy.value = true;
  try {
    if (!toClipboard && revealed.value[c.id]) {
      delete revealed.value[c.id];
      return;
    }
    const value = await sensitive(() =>
      request<{ secret: string }>(`/credentials/${c.id}/reveal`, "POST"),
    );
    if (toClipboard) await copy(value.secret);
    else {
      revealed.value[c.id] = value.secret;
      if (timers.has(c.id)) clearTimeout(timers.get(c.id));
      timers.set(
        c.id,
        setTimeout(() => delete revealed.value[c.id], 30000),
      );
    }
  } catch (err) {
    error.value = message(err);
  } finally {
    busy.value = false;
  }
}
async function saveCredential() {
  error.value = "";
  success.value = "";
  busy.value = true;
  try {
    await sensitive(() =>
      request(
        `/servers/${props.server.id}/credentials${credential.id ? "/" + credential.id : ""}`,
        credential.id ? "PUT" : "POST",
        {
          title: credential.title,
          kind: credential.kind,
          secret: credential.secret,
        },
      ),
    );
    credential.secret = "";
    credentialForm.value = false;
    success.value = "凭据已加密保存";
    await load();
    emit("changed");
  } catch (err) {
    error.value = message(err);
  } finally {
    busy.value = false;
  }
}
async function editCredential(c?: Credential) {
  clearSecrets();
  Object.assign(
    credential,
    c
      ? { id: c.id, title: c.title, kind: c.kind, secret: "" }
      : { id: "", title: "", kind: "password", secret: "" },
  );
  credentialForm.value = true;
  await nextTick();
  credentialTitle.value?.focus();
}
async function removeCredential(c: Credential) {
  if (!confirm(`确定删除凭据“${c.title}”？`)) return;
  error.value = "";
  success.value = "";
  busy.value = true;
  try {
    await sensitive(() => request(`/credentials/${c.id}`, "DELETE"));
    delete revealed.value[c.id];
    success.value = "凭据已删除";
    await load();
    emit("changed");
  } catch (err) {
    error.value = message(err);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <div class="detail-body server-detail">
    <header class="detail-toolbar">
      <span
        :class="['badge', server.status === 'active' ? 'green' : 'muted']"
        >{{ server.status === "active" ? "使用中" : "已归档" }}</span
      >
      <span v-if="server.billing.period !== 'free'" class="auto-renew">
        自动续费{{ server.billing.auto_renew ? "已开启" : "未开启" }}
      </span>
      <div class="detail-actions">
        <button
          v-if="server.ssh_host"
          class="button secondary"
          @click="
            copy(sshCommand(server.ssh_host, server.ssh_port, server.ssh_user))
          "
        >
          <Copy :size="14" />SSH 命令
        </button>
        <button class="button secondary" @click="emit('edit')">
          <Pencil :size="14" />编辑
        </button>
        <button class="button primary" @click="requestPayment">登记付款</button>
      </div>
    </header>
    <p v-if="error" class="error-box" role="alert">{{ error }}</p>
    <p v-if="success" ref="feedback" class="success-box" role="status">{{ success }}</p>
    <p v-if="loadError" class="error-box" role="alert">
      {{ loadError }}
      <button class="text-button" @click="load">重新加载凭据</button>
    </p>
    <ServerBillingOverview :server="server" :events="events" />
    <button v-if="payments.length" class="history-link" @click="historySection?.focus()">
      <ReceiptText :size="14" />查看 {{ payments.length }} 笔付款记录
    </button>
    <ServerInformation :server="server" @copy="copy">
      <template #credentials>
        <ServerInfoRow v-if="demo" label="登录凭据">试用环境不保存凭据</ServerInfoRow>
        <ServerInfoRow v-else-if="recordsLoading && !recordsLoaded" label="登录凭据"
          >正在读取…</ServerInfoRow
        >
        <ServerInfoRow
          v-else-if="recordsLoaded && !credentials.length"
          label="登录密码"
          ><span class="muted-value">未保存</span
          ><button class="text-button inline-add" @click="editCredential()">
            添加
          </button></ServerInfoRow
        >
        <ServerInfoRow
          v-for="c in credentials"
          :key="c.id"
          :label="c.kind === 'password' ? '登录密码' : 'SSH 私钥'"
          :hint="c.title !== (c.kind === 'password' ? '登录密码' : 'SSH 私钥') ? c.title : undefined"
        >
          <div class="inline-credential">
            <pre
              v-if="revealed[c.id] && c.kind === 'private_key'"
              class="secret-text"
              >{{ revealed[c.id] }}</pre>
            <code v-else-if="revealed[c.id]" class="secret-text">{{
              revealed[c.id]
            }}</code><span v-else class="secret-mask" :title="c.title"
              >••••••••</span
            >
            <span class="credential-buttons"
              ><button
                class="icon-button"
                :aria-label="`${revealed[c.id] ? '隐藏' : '查看'} ${c.title}`"
                :title="revealed[c.id] ? '隐藏' : '查看'"
                :disabled="busy"
                @click="reveal(c)"
              >
                <component :is="revealed[c.id] ? EyeOff : Eye" :size="16" /></button
              ><button
                class="icon-button"
                :aria-label="`复制 ${c.title}`"
                title="复制凭据"
                :disabled="busy"
                @click="reveal(c, true)"
              >
                <Copy :size="15" /></button
              ><button
                class="icon-button"
                aria-label="修改凭据"
                title="修改凭据"
                :disabled="busy"
                @click="editCredential(c)"
              >
                <Pencil :size="14" /></button
              ><button
                class="icon-button danger"
                aria-label="删除凭据"
                title="删除凭据"
                :disabled="busy"
                @click="removeCredential(c)"
              >
                <Trash2 :size="14" /></button
            ></span>
          </div>
        </ServerInfoRow>
        <ServerInfoRow v-if="credentials.length" label=""
          ><button class="text-button" @click="editCredential()">
            <Plus :size="14" />添加凭据
          </button></ServerInfoRow
        >
      </template>
      <template #credential-form
        ><form
          v-if="credentialForm"
          class="detail-entry-form"
          @submit.prevent="saveCredential"
        >
          <h3>{{ credential.id ? "修改凭据" : "添加凭据" }}</h3>
          <div class="field-grid">
            <label
              >名称<input
                ref="credentialTitle"
                v-model="credential.title"
                required
                maxlength="120"
                placeholder="例如：运维账户私钥" /></label
            ><label
              >类型<select
                v-model="credential.kind"
                :disabled="!!credential.id"
              >
                <option value="password">登录密码</option>
                <option value="private_key">SSH 私钥</option>
              </select></label
            >
          </div>
          <label
            >{{ credential.id ? "新内容（留空保留原内容）" : "凭据内容"
            }}<textarea
              v-if="credential.kind === 'private_key'"
              v-model="credential.secret"
              :required="!credential.id"
              rows="6"
              autocomplete="off"
              spellcheck="false"
            ></textarea
            ><input
              v-else
              v-model="credential.secret"
              type="password"
              :required="!credential.id"
              autocomplete="new-password"
              maxlength="65536"
          /></label>
          <div class="form-footer">
            <button
              type="button"
              class="button secondary"
              :disabled="busy"
              @click="
                credentialForm = false;
                credential.secret = '';
              "
            >
              取消</button
            ><button class="button primary" :disabled="busy">
              {{ busy ? "正在保存…" : "加密保存" }}
            </button>
          </div>
        </form>
        <p v-if="!demo" class="detail-footnote">
          <LockKeyhole :size="13" />查看凭据需验证身份，明文 30 秒后自动隐藏。
        </p>
      </template>
    </ServerInformation>
    <div class="detail-payment-section">
      <section ref="historySection" class="detail-payment-history" aria-label="付款记录" tabindex="-1">
        <div class="detail-section-heading">
          <h3>
            <ReceiptText :size="16" />付款记录<span class="count">{{
              payments.length
            }}</span>
          </h3>
          <button class="text-button" @click="requestPayment">
            <Plus :size="14" />登记付款
          </button>
        </div>
        <div
          v-if="!payments.length"
          class="detail-history-empty"
        >
          尚未登记付款，保存后会显示在这里。
        </div>
        <div
          v-for="p in visiblePayments"
          :key="p.id"
          class="detail-payment-item"
        >
          <div>
            <strong>{{ p.paid_on }}</strong>
            <p>{{ p.note || "服务器付款" }}</p>
            <PaymentDates class="detail-record-dates" :payment="p" />
          </div>
          <strong
            >{{ money(p.amount_minor, p.currency) }}
            <small>{{ p.currency }}</small></strong
          >
        </div>
        <TablePager
          v-if="payments.length > 5"
          v-model:page="paymentPage"
          :total="payments.length"
          :page-size="5"
        />
      </section>
    </div>
    <div class="copy-feedback" :role="copyState?.failed ? 'alert' : 'status'">
      <span v-if="copyState" :class="{ failed: copyState.failed }">
        <component :is="copyState.failed ? AlertCircle : Check" :size="14" />{{ copyState.text }}
      </span>
    </div>
  </div>
</template>
<style scoped>
.detail-toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}
.detail-actions {
  margin-left: auto;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.detail-actions .button {
  font-size: 12px;
  padding: 6px 10px;
}
.auto-renew { color: var(--muted); font-size: 12px; }
.history-link {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 6px 0 -8px auto;
  padding: 6px 2px;
  color: var(--accent-strong);
  font-size: 12px;
  border: 0;
  background: transparent;
}
.history-link:hover { text-decoration: underline; }
.copy-feedback {
  position: sticky;
  bottom: 12px;
  height: 0;
  display: flex;
  justify-content: center;
  align-items: flex-end;
  pointer-events: none;
}
.copy-feedback span {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: #20333e;
  color: white;
  padding: 9px 15px;
  border-radius: 7px;
  font-size: 13px;
}
.copy-feedback .failed { background: #923a30; }
.copy-feedback svg { flex: none; }
.muted-value {
  color: #8b919a;
}
.inline-add {
  margin-left: 14px;
}
.inline-credential {
  display: flex;
  flex-wrap: wrap;
  align-items: start;
  gap: 4px 8px;
}
.secret-mask {
  font-size: 14px;
  letter-spacing: 1px;
  line-height: 28px;
  color: #313842;
}
.credential-buttons {
  display: inline-flex;
  flex: none;
  gap: 2px;
}
.credential-buttons .icon-button {
  width: 26px;
  height: 28px;
}
.secret-text {
  font-size: 13px;
  font-weight: 400;
  line-height: 1.6;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
  min-width: 0;
  margin: 0;
  padding: 4px 0;
  max-height: 180px;
  overflow: auto;
}
.detail-footnote {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--muted);
  font-size: 11px;
  line-height: 1.7;
  margin-top: 7px;
}
.detail-entry-form {
  border: 1px solid #e2e6eb;
  border-radius: 8px;
  background: #fafbfc;
  padding: 16px;
  margin-block: 14px;
}
.detail-entry-form h3 {
  font-size: 14px;
  margin-bottom: 12px;
  color: #303844;
}
.detail-entry-form > .field-grid {
  margin-bottom: 14px;
}
.detail-payment-section {
  border-top: 1px solid #e5e7eb;
  margin-top: 14px;
  padding-top: 14px;
}
.detail-section-heading {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-bottom: 9px;
}
.detail-section-heading h3 {
  display: flex;
  align-items: center;
  gap: 7px;
  color: #203e4a;
}
.detail-section-heading h3 svg { color: var(--accent-strong); }
.detail-payment-history:focus-visible { outline: 2px solid #70b9ae; outline-offset: 4px; }
.detail-payment-item {
  display: flex;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 6px 14px;
  overflow-wrap: anywhere;
  padding: 10px 0;
  border-top: 1px solid #edf0f3;
  font-size: 13px;
  color: #333c48;
}
.detail-payment-item p {
  margin-top: 5px;
  font-size: 12px;
  color: #7a8491;
}
.detail-payment-item small {
  font-size: 11px;
  color: #8a929d;
}
.detail-record-dates { margin-top: 6px; }
.detail-history-empty {
  font-size: 12px;
  color: #89929e;
  padding-block: 12px;
}
@media (max-width: 600px) {
  .detail-toolbar {
    gap: 7px;
    margin-bottom: 10px;
  }
  .detail-actions {
    gap: 5px;
    justify-content: flex-end;
  }
  .detail-actions .button {
    padding: 7px 8px;
    font-size: 11px;
  }
  .detail-entry-form {
    padding: 15px;
  }
  .inline-credential {
    gap: 4px;
  }
  .credential-buttons .icon-button {
    width: 35px;
    height: 36px;
  }
}
</style>
