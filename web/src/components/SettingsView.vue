<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from "vue";
import {
  BellRing,
  Download,
  ExternalLink,
  KeyRound,
  RefreshCw,
  ShieldCheck,
} from "@lucide/vue";
import { downloadBackup, message, request, sensitive } from "../api";
import type { Audit, NotificationConfig, Server } from "../models";
import SectionTabs from "./SectionTabs.vue";
import AuditHistory from "./AuditHistory.vue";
import { settingsSections, type SettingsSection } from "../navigation";

const props = defineProps<{
  demo: boolean;
  timezone: string;
  automaticBackup: boolean;
  servers: Server[];
  section: SettingsSection;
}>();
const emit = defineEmits<{
  passwordChanged: [];
  open: [id: string];
  navigate: [section: SettingsSection];
}>();
const tab = computed({
  get: () => props.section,
  set: (section: SettingsSection) => emit("navigate", section),
});
const config = reactive<NotificationConfig>({
  enabled: false,
  configured: false,
  host: "",
});
const enabled = ref(false);
const webhook = ref("");
const editWebhook = ref(false);
const clearWebhook = ref(false);
const backupPassword = ref("");
const backupConfirmation = ref("");
const password = ref("");
const passwordConfirmation = ref("");
const audit = ref<Audit[]>([]);
const busy = ref("");
const feedbackTab = ref("notifications");
const error = ref("");
const success = ref("");
const loadError = ref("");
const loaded = ref(false);
const loading = ref(false);
const notificationDirty = computed(
  () =>
    enabled.value !== config.enabled ||
    webhook.value !== "" ||
    clearWebhook.value,
);
const items = settingsSections;
async function load() {
  loading.value = true;
  loadError.value = "";
  try {
    const [cfg, logs] = await Promise.all([
      request<NotificationConfig>("/settings/notifications"),
      request<Audit[]>("/audit"),
    ]);
    Object.assign(config, cfg);
    enabled.value = cfg.enabled;
    audit.value = logs;
    loaded.value = true;
  } catch (err) {
    loadError.value = message(err);
  } finally {
    loading.value = false;
  }
}
onMounted(load);
async function refreshAudit() {
  loading.value = true;
  loadError.value = "";
  try {
    audit.value = await request<Audit[]>("/audit");
  } catch (err) {
    loadError.value = message(err);
  } finally {
    loading.value = false;
  }
}
watch(tab, () => {
  backupPassword.value = "";
  backupConfirmation.value = "";
  password.value = "";
  passwordConfirmation.value = "";
  error.value = "";
  success.value = "";
});
async function action(name: string, operation: () => Promise<void>) {
  busy.value = name;
  feedbackTab.value = tab.value;
  error.value = "";
  success.value = "";
  try {
    await operation();
  } catch (err) {
    error.value = message(err);
  } finally {
    busy.value = "";
  }
}
function saveNotifications() {
  return action("notification", async () => {
    await sensitive(() =>
      request("/settings/notifications", "PUT", {
        enabled: clearWebhook.value ? false : enabled.value,
        webhook_url: webhook.value.trim(),
        clear: clearWebhook.value,
      }),
    );
    webhook.value = "";
    clearWebhook.value = false;
    editWebhook.value = false;
    success.value = "通知设置已保存";
    await load();
  });
}
function testNotification() {
  return action("test", async () => {
    await sensitive(() => request("/settings/notifications/test", "POST"));
    success.value = "测试通知已发送，请检查接收端";
  });
}
function exportBackup() {
  return action("backup", async () => {
    if (backupPassword.value !== backupConfirmation.value)
      throw new Error("两次备份密码不一致");
    await downloadBackup(backupPassword.value);
    backupPassword.value = "";
    backupConfirmation.value = "";
    success.value = "加密备份已下载，请单独保管备份密码和原始密钥";
    await refreshAudit();
  });
}
function changePassword() {
  return action("password", async () => {
    if (password.value !== passwordConfirmation.value)
      throw new Error("两次登录密码不一致");
    await sensitive(() =>
      request("/password", "POST", { password: password.value }),
    );
    password.value = "";
    passwordConfirmation.value = "";
    emit("passwordChanged");
  });
}
</script>

<template>
  <p v-if="loadError" class="error-box" role="alert">
    {{ loadError }} <button class="text-button" @click="load">重新加载</button>
  </p>
  <div v-if="loading && !loaded" class="panel loading-panel">
    <RefreshCw :size="20" class="spin" />
    <p>正在读取设置…</p>
  </div>
  <SectionTabs
    v-if="loaded"
    v-model="tab"
    label="设置分类"
    :items="items"
    class="settings-content"
  >
    <p v-if="error && feedbackTab === tab" class="error-box" role="alert">
      {{ error }}
    </p>
    <p v-if="success && feedbackTab === tab" class="success-box" role="status">
      {{ success }}
    </p>

    <div v-if="demo && tab !== 'history'" class="panel empty">
      <ShieldCheck :size="25" />
      <h3>试用环境不处理敏感设置</h3>
      <p>通知配置、加密备份和登录密码修改仅在正式实例中开放。</p>
      <button class="text-button" @click="emit('navigate', 'history')">查看试用操作记录</button>
    </div>
    <template v-else-if="tab === 'notifications'">
      <section class="panel preference-panel">
        <header class="preference-heading">
          <span class="card-icon blue"><BellRing :size="20" /></span>
          <div>
            <h3>续费通知</h3>
            <p>让重要日期提前提醒你</p>
          </div>
          <span :class="['badge', config.enabled ? 'green' : 'muted']">{{
            config.enabled ? "已开启" : config.configured ? "已关闭" : "未配置"
          }}</span>
        </header>
        <form class="preference-form" @submit.prevent="saveNotifications">
          <label class="preference-toggle"
            ><span
              ><strong>启用外部通知</strong
              ><small>到期前 30、7、1 天，以及到期当天提醒</small></span
            ><input
              v-model="enabled"
              type="checkbox"
              :disabled="!!busy || clearWebhook"
          /></label>
          <div v-if="config.configured && !editWebhook" class="saved-webhook">
            <span
              ><small>当前接收端</small><strong>{{ config.host }}</strong></span
            ><button
              type="button"
              class="text-button"
              :disabled="!!busy"
              @click="editWebhook = true"
            >
              更换地址
            </button>
          </div>
          <label v-else
            >接收地址（Webhook）<input
              v-model="webhook"
              type="url"
              autocomplete="off"
              spellcheck="false"
              :required="enabled && !config.configured"
              placeholder="https://your-service.example/webhook"
          /></label>
          <p v-if="editWebhook && config.configured" class="field-hint">
            留空保留当前地址。
          </p>
          <details class="preference-help">
            <summary>接收要求与提醒规则</summary>
            <p>
              接收端需支持公网 HTTPS（443 端口）JSON POST
              请求。付款日与到期日相同时合并提醒；启用自动续费的服务器也会提醒，以便核实扣款。
            </p>
            <p>发送失败最多尝试 3 次，具体结果可在“续费提醒”中查看。</p>
          </details>
          <details v-if="config.configured" class="preference-help">
            <summary>移除接收地址</summary>
            <label class="check-field"
              ><input
                v-model="clearWebhook"
                type="checkbox"
              />移除已保存地址，同时关闭外部通知</label
            >
          </details>
          <footer class="preference-actions">
            <span v-if="notificationDirty" class="unsaved-label"
              >有未保存的更改</span
            >
            <div class="button-row">
              <button
                type="button"
                class="button secondary"
                :disabled="!!busy || !config.configured || notificationDirty"
                @click="testNotification"
              >
                {{ busy === "test" ? "正在发送…" : "发送测试" }}</button
              ><button
                class="button primary"
                :disabled="!!busy || !notificationDirty"
              >
                {{ busy === "notification" ? "正在保存…" : "保存设置" }}
              </button>
            </div>
          </footer>
        </form>
      </section>
      <p class="preference-footnote">
        站内提醒始终可用，通知设置用于发送到外部接收端。
      </p>
    </template>

    <template v-else-if="tab === 'backup'">
      <section class="panel preference-panel">
        <header class="preference-heading">
          <span class="card-icon blue"><Download :size="20" /></span>
          <div>
            <h3>下载完整备份</h3>
            <p>包含资产、付款记录和加密凭据</p>
          </div>
        </header>
        <form class="preference-form" @submit.prevent="exportBackup">
          <div class="field-grid">
            <label
              >备份密码<input
                v-model="backupPassword"
                type="password"
                minlength="12"
                maxlength="256"
                required
                autocomplete="new-password"
                placeholder="至少 12 位" /></label
            ><label
              >确认备份密码<input
                v-model="backupConfirmation"
                type="password"
                minlength="12"
                maxlength="256"
                required
                autocomplete="new-password"
                placeholder="再次输入备份密码"
            /></label>
          </div>
          <p class="field-hint">
            恢复需要此密码和原始凭据密钥，请分别安全保管。
          </p>
          <footer class="preference-actions">
            <span class="preference-action-note"
              >文件下载后请保留一份异机副本</span
            ><button class="button primary" :disabled="!!busy">
              <Download :size="16" />{{
                busy === "backup" ? "正在生成…" : "下载加密备份"
              }}
            </button>
          </footer>
        </form>
      </section>
      <section class="panel preference-status-card">
        <ShieldCheck :size="20" />
        <div>
          <h3>每日自动备份</h3>
          <p>
            {{
              automaticBackup
                ? "每天保存一份本地加密备份，保留最近 7 份。"
                : "尚未启用，可在部署配置中开启。"
            }}
          </p>
        </div>
        <span :class="['badge', automaticBackup ? 'green' : 'muted']">{{
          automaticBackup ? "已启用" : "未启用"
        }}</span>
      </section>
      <details class="panel preference-guide">
        <summary>如何恢复备份？</summary>
        <ol>
          <li>准备备份文件、备份密码和对应的原始凭据密钥。</li>
          <li>停止服务，按部署文档恢复到一个新的数据目录。</li>
          <li>核验资产、付款记录与凭据可读后，再切换到恢复后的目录。</li>
        </ol>
      </details>
    </template>

    <template v-else-if="tab === 'security'">
      <section class="panel preference-panel">
        <header class="preference-heading">
          <span class="card-icon purple"><KeyRound :size="20" /></span>
          <div>
            <h3>修改登录密码</h3>
            <p>更新后，所有设备需要重新登录</p>
          </div>
        </header>
        <form class="preference-form" @submit.prevent="changePassword">
          <div class="field-grid">
            <label
              >新登录密码<input
                v-model="password"
                type="password"
                minlength="12"
                maxlength="256"
                required
                autocomplete="new-password"
                placeholder="至少 12 位" /></label
            ><label
              >确认新密码<input
                v-model="passwordConfirmation"
                type="password"
                minlength="12"
                maxlength="256"
                required
                autocomplete="new-password"
                placeholder="再次输入新密码"
            /></label>
          </div>
          <footer class="preference-actions">
            <span class="preference-action-note">保存前需要验证当前密码</span
            ><button class="button primary" :disabled="!!busy">
              {{ busy === "password" ? "正在保存…" : "更新登录密码" }}
            </button>
          </footer>
        </form>
      </section>
      <section class="panel preference-facts">
        <div><span>自动退出</span><strong>30 分钟无操作</strong></div>
        <div><span>敏感信息</span><strong>查看或修改前验证身份</strong></div>
        <div>
          <span>账期时区</span><strong>{{ timezone }}</strong>
        </div>
      </section>
      <details class="panel preference-guide">
        <summary>访问与密钥说明</summary>
        <p>
          建议通过自己的私有网络和 HTTPS
          访问。凭据加密用于保护数据库或备份单独泄露的情况，应用运行时可以解密。
        </p>
        <p>
          登录密码与凭据加密密钥独立管理。修改登录密码不会改变原始密钥，恢复备份时仍需对应密钥。
        </p>
        <a
          class="text-button"
          href="https://tailscale.com/docs/features/tailscale-serve"
          target="_blank"
          rel="noopener noreferrer"
          >私网访问配置参考<ExternalLink :size="14"
        /></a>
      </details>
    </template>

    <AuditHistory
      v-if="tab === 'history'"
      :entries="audit"
      :servers="servers"
      :timezone="timezone"
      :loading="loading"
      @refresh="refreshAudit"
      @open="emit('open', $event)"
    />
  </SectionTabs>
</template>

<style scoped>
.settings-content {
  max-width: 960px;
}
.preference-panel {
  max-width: 960px;
}
.preference-heading {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 16px 18px;
  border-bottom: 1px solid #edf0f4;
}
.preference-heading > div {
  flex: 1;
  min-width: 0;
}
.preference-heading h3 {
  font-size: 14px;
}
.preference-heading p {
  color: #8290a3;
  font-size: 12px;
  margin-top: 5px;
  line-height: 1.6;
}
.preference-form {
  padding: 18px;
}
.preference-toggle {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding-bottom: 16px;
  margin-bottom: 16px;
  border-bottom: 1px solid #edf0f4;
}
.preference-toggle strong {
  display: block;
  color: #55647a;
  font-size: 13px;
  font-weight: 500;
}
.preference-toggle small {
  display: block;
  color: #8491a4;
  font-size: 11px;
  margin-top: 5px;
  line-height: 1.7;
}
.preference-toggle > input {
  width: 18px;
  height: 18px;
}
.saved-webhook {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  padding: 13px 15px;
  border: 1px solid #e7ecf2;
  background: #fafbfd;
  border-radius: 7px;
}
.saved-webhook small {
  display: block;
  color: #8d99aa;
  font-size: 11px;
}
.saved-webhook strong {
  display: block;
  color: #5f6c80;
  font-size: 13px;
  margin-top: 6px;
  overflow-wrap: anywhere;
}
.saved-webhook .text-button {
  flex: none;
}
.preference-help {
  margin-top: 18px;
  color: #8491a4;
  font-size: 12px;
  line-height: 1.9;
}
.preference-help summary {
  cursor: pointer;
  color: #7c899d;
  font-size: 11px;
}
.preference-help p {
  margin: 10px 0 0;
}
.preference-help .check-field {
  margin-top: 12px;
  font-size: 12px;
}
.preference-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 15px;
  margin-top: 18px;
  padding-top: 14px;
  border-top: 1px solid #edf0f4;
}
.preference-actions > .button,
.preference-actions > .button-row {
  margin-left: auto;
}
.preference-action-note,
.unsaved-label {
  color: #8895a7;
  font-size: 11px;
  line-height: 1.7;
}
.unsaved-label {
  color: #b1855b;
}
.preference-footnote {
  margin: 17px 2px 0;
  color: #8c98aa;
  font-size: 11px;
}
.preference-status-card {
  display: flex;
  align-items: center;
  gap: 13px;
  max-width: 960px;
  padding: 16px 18px;
  margin-top: 14px;
}
.preference-status-card > svg {
  color: #8baf9d;
  flex: none;
}
.preference-status-card > div {
  flex: 1;
  min-width: 0;
}
.preference-status-card h3 {
  font-size: 13px;
}
.preference-status-card p {
  color: #8491a4;
  font-size: 11px;
  margin-top: 7px;
  line-height: 1.7;
}
.preference-facts {
  max-width: 960px;
  padding: 3px 18px;
  margin-top: 14px;
}
.preference-facts > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding: 12px 0;
  border-bottom: 1px solid #edf0f4;
  font-size: 12px;
}
.preference-facts > div:last-child {
  border: 0;
}
.preference-facts span {
  color: #8c98aa;
}
.preference-facts strong {
  font-size: 12px;
  font-weight: 450;
  color: #69778d;
}
.preference-guide {
  max-width: 960px;
  margin-top: 14px;
  padding: 14px 18px;
  color: #8491a4;
  font-size: 12px;
  line-height: 1.9;
}
.preference-guide summary {
  cursor: pointer;
  color: #66758c;
}
.preference-guide p,
.preference-guide ol {
  margin-top: 13px;
}
.preference-guide ol {
  padding-left: 19px;
  margin-bottom: 0;
}
.preference-guide .text-button {
  margin-top: 13px;
}
@media (max-width: 700px) {
  .preference-heading {
    padding: 14px;
    gap: 10px;
  }
  .preference-heading h3 {
    font-size: 13px;
  }
  .preference-heading p {
    font-size: 11px;
  }
  .preference-form {
    padding: 14px;
  }
  .preference-form .field-grid {
    grid-template-columns: 1fr;
    gap: 14px;
  }
  .preference-actions {
    gap: 12px;
    margin-top: 16px;
  }
  .preference-status-card {
    padding: 14px;
  }
  .preference-facts {
    padding: 3px 14px;
  }
  .preference-guide {
    padding: 14px;
  }
  .preference-actions > .button-row {
    width: 100%;
    justify-content: flex-end;
  }

}
</style>
