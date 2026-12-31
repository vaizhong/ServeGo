<script setup lang="ts">
import {
  KeepAlive,
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  useTemplateRef,
  watch,
} from "vue";
import {
  AlertCircle,
  Bell,
  BellRing,
  Check,
  ChevronRight,
  FileSpreadsheet,
  LayoutGrid,
  LogOut,
  Plus,
  Search,
  Server as ServerIcon,
  Settings2,
  ShieldCheck,
  Wallet,
  RefreshCw,
} from "@lucide/vue";
import { useFeedback } from "./useFeedback";
import { getSession, message, request, setVerification } from "./api";
import { providerRegion } from "./format";
import { paymentPeriodLabel, paymentsInPeriod, paymentTotals } from "./paymentPresentation";
import { portfolioCosts } from "./serverPresentation";
import type { Payment, ReminderData, Server, Session } from "./models";
import AuthView from "./components/AuthView.vue";
import Modal from "./components/Modal.vue";
import ServerForm from "./components/ServerForm.vue";
import ServerDetail from "./components/ServerDetail.vue";
import PaymentForm from "./components/PaymentForm.vue";
import SettingsView from "./components/SettingsView.vue";
import BillingView from "./components/BillingView.vue";
import RemindersView from "./components/RemindersView.vue";
import CalendarExport from "./components/CalendarExport.vue";
import PortfolioSummary from "./components/PortfolioSummary.vue";
import AssetToolbar from "./components/AssetToolbar.vue";
import AssetTable from "./components/AssetTable.vue";
import InventoryTransfer from "./components/InventoryTransfer.vue";
import TablePager from "./components/TablePager.vue";
import { hasFilters, initialFilters, nextServerEvents, selectServers, type ServerSort } from "./serverList";
import { readLocation, type SettingsSection } from "./navigation";

const session = ref<Session>();
const booting = ref(true);
const bootError = ref("");
const loading = ref(false);
const checkingReminders = ref(false);
const loaded = ref(false);
const error = ref("");
const { notice: toast, notify, copy } = useFeedback();
const servers = ref<Server[]>([]);
const payments = ref<Payment[]>([]);
const reminderData = ref<ReminderData>({ events: [], deliveries: [] });
const view = ref("assets");
const settingsSection = ref<SettingsSection>("notifications");
const reminderMonth = ref("");
const billingPeriod = ref("");
const authError = ref("");
const assetFilters = ref(initialFilters());
const assetPanel = ref<HTMLElement>();
const assetPage = ref(1);
const assetSort = ref<ServerSort>({ key: "date", direction: "asc" });
const formOpen = ref(false);
const transferOpen = ref(false);
const editing = ref<Server>();
const selectedID = ref("");
const serverDetail = useTemplateRef("serverDetail");
const payingID = ref("");
const selected = computed(() =>
  servers.value.find((s) => s.id === selectedID.value),
);
const payingServer = computed(() => servers.value.find((s) => s.id === payingID.value));
const verificationOpen = ref(false);
const verificationPassword = ref("");
const verificationError = ref("");
const verificationBusy = ref(false);
let resolveVerification: ((value: boolean) => void) | undefined;
let idleTimer: ReturnType<typeof setTimeout> | undefined;
const titles: Record<string, { title: string; subtitle: string }> = {
  assets: { title: "服务器资产", subtitle: "配置、凭据和续费，一处管理。" },
  billing: {
    title: "费用与账单",
    subtitle: "按原币核对预算和实际付款。",
  },
  reminders: { title: "续费提醒", subtitle: "核对待办，按月查看付款与到期日。" },
  settings: { title: "系统设置", subtitle: "管理通知、安全和数据备份。" },
};
const nextEvents = computed(() => nextServerEvents(reminderData.value.events));
const dueCount = computed(() =>
  [...nextEvents.value.values()].filter((e) => e.days <= 30).length,
);
const providerCount = computed(() => new Set(
  servers.value.filter((s) => s.status === "active" && s.provider).map((s) => s.provider),
).size);
const inventory = computed(() =>
  selectServers(servers.value, nextEvents.value, assetFilters.value, assetSort.value),
);
const filtered = computed(() => inventory.value.rows);
const pageSize = 10;
const visibleAssets = computed(() =>
  filtered.value.slice((assetPage.value - 1) * pageSize, assetPage.value * pageSize),
);
watch([assetFilters, assetSort], () => { assetPage.value = 1; });
watch(() => filtered.value.length, (total) => {
  assetPage.value = Math.min(assetPage.value, Math.max(1, Math.ceil(total / pageSize)));
});
function sortAssets(key: ServerSort["key"]) {
  assetSort.value = {
    key,
    direction: assetSort.value.key === key && assetSort.value.direction === "asc"
      ? "desc" : "asc",
  };
}
const costs = computed(() => portfolioCosts(servers.value));
const summaryIsFiltered = computed(() => view.value === "assets" && hasFilters(assetFilters.value));
const summaryServers = computed(() => summaryIsFiltered.value ? filtered.value : servers.value);
const summaryCosts = computed(() => summaryIsFiltered.value ? portfolioCosts(filtered.value) : costs.value);
const pricesComplete = computed(() =>
  assetFilters.value.missingPriceOnly && assetFilters.value.status === "active" && costs.value.missing === 0,
);
const paidTotals = computed(() => paymentTotals(paymentsInPeriod(payments.value, billingPeriod.value)));

function hashChange() {
  const location = readLocation(window.location.hash);
  view.value = location.view;
  settingsSection.value = location.settingsSection;
  reminderMonth.value = location.reminderMonth;
  billingPeriod.value = location.billingPeriod;
}
function navigateBilling(period: string) {
  window.location.hash = period ? `#billing/${period}` : "#billing";
}
function navigateReminders(month: string) {
  window.location.hash = month ? `#reminders/${month}` : "#reminders";
}
function navigateSettings(section: SettingsSection) {
  window.location.hash = `#settings/${section}`;
}
watch([view, settingsSection, reminderMonth, billingPeriod], () => {
  selectedID.value = "";
  payingID.value = "";
  formOpen.value = false;
  transferOpen.value = false;
  editing.value = undefined;
  finishVerification(false);
  void nextTick(() => window.scrollTo({ top: 0, behavior: "instant" }));
});
async function load() {
  loading.value = true;
  error.value = "";
  try {
    const [s, p, r] = await Promise.all([
      request<Server[]>("/servers"),
      request<Payment[]>("/payments"),
      request<ReminderData>("/reminders"),
    ]);
    servers.value = s;
    payments.value = p;
    reminderData.value = r;
    loaded.value = true;
  } catch (err) {
    error.value = err instanceof TypeError ? "无法连接到服务，请检查网络后重试。" : message(err);
  } finally {
    loading.value = false;
  }
}
async function boot() {
  booting.value = true;
  bootError.value = "";
  try {
    session.value = await getSession();
    if (session.value.authenticated) {
      await load();
      resetIdle();
    }
  } catch (err) {
    bootError.value = message(err);
  } finally {
    booting.value = false;
  }
}
async function signedIn(current: Session) {
  session.value = current;
  authError.value = "";
  await load();
  resetIdle();
}
function clearSession() {
  if (session.value) session.value.authenticated = false;
  selectedID.value = "";
  payingID.value = "";
  formOpen.value = false;
  transferOpen.value = false;
  editing.value = undefined;
  resetFilters();
  servers.value = [];
  payments.value = [];
  reminderData.value = { events: [], deliveries: [] };
  loaded.value = false;
  finishVerification(false);
  clearTimeout(idleTimer);
}
async function logout() {
  try {
    await request("/logout", "POST");
    clearSession();
  } catch (err) {
    error.value = message(err);
  }
}
function expired() {
  clearSession();
  authError.value = "登录已过期，请重新登录";
}
function resetIdle() {
  clearTimeout(idleTimer);
  if (session.value?.authenticated)
    idleTimer = setTimeout(
      () => {
        void logout();
      },
      30 * 60 * 1000,
    );
}
function finishVerification(verified: boolean) {
  verificationPassword.value = "";
  verificationError.value = "";
  verificationOpen.value = false;
  resolveVerification?.(verified);
  resolveVerification = undefined;
}
async function verify() {
  verificationBusy.value = true;
  verificationError.value = "";
  try {
    await request("/reauth", "POST", { password: verificationPassword.value });
    finishVerification(true);
  } catch (err) {
    verificationError.value = message(err);
  } finally {
    verificationBusy.value = false;
  }
}
setVerification(
  () =>
    new Promise((resolve) => {
      resolveVerification = resolve;
      verificationPassword.value = "";
      verificationError.value = "";
      verificationOpen.value = true;
    }),
);
function openServer(id: string) {
  selectedID.value = id;
}
function openPayment(id: string) {
  payingID.value = id;
}
async function paymentSaved() {
  payingID.value = "";
  if (serverDetail.value) serverDetail.value.showSaved("付款记录已保存");
  else notify("付款记录已保存");
  await load();
}
function resetFilters() {
  assetFilters.value = initialFilters();
}
async function showAssetSubset(kind: "due" | "missing_price") {
  assetFilters.value = {
    ...initialFilters(),
    date: kind === "due" ? "due" : "all",
    missingPriceOnly: kind === "missing_price",
  };
  if (view.value !== "assets") {
    window.location.hash = "#assets";
    return;
  }
  await nextTick();
  assetPanel.value?.scrollIntoView({ block: "start", behavior: "auto" });
}

function createServer() {
  editing.value = undefined;
  formOpen.value = true;
}
async function imported(count: number, archived: boolean) {
  transferOpen.value = false;
  resetFilters();
  if (archived) assetFilters.value.status = "";
  await load();
  notify(`已导入 ${count} 台服务器`);
}
function editServer() {
  editing.value = selected.value;
  selectedID.value = "";
  formOpen.value = true;
}
function cancelServerForm() {
  formOpen.value = false;
  if (editing.value) openServer(editing.value.id);
}
async function saved(server: Server) {
  formOpen.value = false;
  await load();
  openServer(server.id);
  await nextTick();
  serverDetail.value?.showSaved("服务器信息已保存");
}
async function checkReminders() {
  checkingReminders.value = true;
  error.value = "";
  try {
    await request("/reminders/check", "POST");
    await load();
    notify("提醒检查完成，发送结果见下方记录");
  } catch (err) {
    error.value = message(err);
  } finally {
    checkingReminders.value = false;
  }
}
onMounted(() => {
  hashChange();
  window.addEventListener("hashchange", hashChange);
  window.addEventListener("session-expired", expired);
  window.addEventListener("pointerdown", resetIdle);
  window.addEventListener("keydown", resetIdle);
  void boot();
});
onBeforeUnmount(() => {
  clearTimeout(idleTimer);
  window.removeEventListener("hashchange", hashChange);
  window.removeEventListener("session-expired", expired);
  window.removeEventListener("pointerdown", resetIdle);
  window.removeEventListener("keydown", resetIdle);
  finishVerification(false);
});
</script>
<template>
  <div v-if="booting || bootError" class="boot-screen">
    <img class="brand-mark" src="/servego.svg" alt="" />
    <p v-if="booting">正在连接你的资产空间…</p>
    <template v-else
      ><p class="error-box">{{ bootError }}</p>
      <button class="button primary" @click="boot">重新连接</button></template
    >
  </div>
  <AuthView v-else-if="session && !session.authenticated" :session="session" :notice="authError" @authenticated="signedIn" />
  <div v-else-if="session" class="app-shell">
    <aside class="sidebar">
      <a href="#assets" class="brand" aria-label="ServeGo 服务器资产"
        ><img class="brand-mark" src="/servego.svg" alt="" /><strong>ServeGo<span>服务器续费台账</span></strong></a
      >
      <div class="nav-label">工作空间</div>
      <nav aria-label="工作空间">
        <a
          href="#assets"
          aria-label="服务器资产"
          title="服务器资产"
          :aria-current="view === 'assets' ? 'page' : undefined"
          :class="{ active: view === 'assets' }"
          ><LayoutGrid :size="19" /><span>服务器资产</span
          ><small>{{ servers.length }}</small></a
        ><a
          href="#billing"
          aria-label="费用与账单"
          title="费用与账单"
          :aria-current="view === 'billing' ? 'page' : undefined"
          :class="{ active: view === 'billing' }"
          ><Wallet :size="19" /><span>费用与账单</span></a
        ><a
          href="#reminders"
          aria-label="续费提醒"
          title="续费提醒"
          :aria-current="view === 'reminders' ? 'page' : undefined"
          :class="{ active: view === 'reminders' }"
          ><BellRing :size="19" /><span>续费提醒</span
          ><small v-if="dueCount" class="nav-badge">{{
            dueCount
          }}</small></a
        ><a
          href="#settings"
          aria-label="系统设置"
          title="系统设置"
          :aria-current="view === 'settings' ? 'page' : undefined"
          :class="{ active: view === 'settings' }"
          ><Settings2 :size="19" /><span>系统设置</span></a
        >
      </nav>
      <div class="sidebar-tools">
        <a v-if="!session.demo" class="sidebar-backup" href="#settings/backup"
          ><ShieldCheck :size="16" />数据与备份<ChevronRight :size="14"
        /></a>
        <div class="sidebar-footer">
          <span class="connection-dot"></span>{{ session.demo ? "本机试用" : "个人空间" }}<span class="version"
            >{{ session.version }}</span
          >
        </div>
      </div>
    </aside>
    <div class="workspace">
      <header class="topbar">
        <div v-if="session.demo" class="demo-indicator">
          <ShieldCheck :size="15" />本机试用<span>关闭进程后清空，请勿填写真实信息</span>
        </div>
        <div v-else class="breadcrumb">
          工作空间<ChevronRight :size="13" /><span>{{
            titles[view].title
          }}</span>
        </div>
        <div class="topbar-actions">
          <a
            href="#reminders"
            class="icon-button notification-button"
            aria-label="查看续费提醒"
            ><Bell :size="18" /><i v-if="dueCount"></i></a
          ><span class="topbar-divider"></span
          ><span class="user-avatar" :title="session.username">{{
            session.username?.slice(0, 1).toUpperCase()
          }}</span
          ><span class="username">{{ session.username }}</span
          ><button class="icon-button" aria-label="退出登录" @click="logout">
            <LogOut :size="17" />
          </button>
        </div>
      </header>
      <main>
        <div class="page-heading">
          <div>
            <h1>{{ titles[view].title }}</h1>
            <p v-if="view === 'assets'" class="asset-overview">
              <span>{{ costs.active }} 台在用</span>
              <span v-if="providerCount" class="provider-count">{{ providerCount }} 家服务商</span>
              <button v-if="costs.missing" @click="showAssetSubset('missing_price')">{{ costs.missing }} 台费用待补充</button>
            </p>
            <p v-else>{{ titles[view].subtitle }}</p>
          </div>
          <div class="heading-actions">
            <button v-if="view === 'assets' && loaded && servers.length" class="button secondary transfer-action"
              aria-label="导入或导出 CSV" @click="transferOpen = true">
              <FileSpreadsheet :size="16" /><span>导入 / 导出</span><span class="short-label">CSV</span>
            </button>
            <button
              v-if="view === 'assets' && loaded && servers.length"
              class="button primary"
              @click="createServer"
            >
              <Plus :size="17" />添加服务器</button>
            <CalendarExport v-if="view === 'reminders' && reminderData.events.length"
              :events="reminderData.events" :timezone="session.timezone" :month="reminderMonth" />
            <button
              v-if="view === 'reminders' && !session.demo"
              class="button secondary"
              :disabled="loading || checkingReminders"
              @click="checkReminders"
            >
              <RefreshCw :size="15" :class="{ spin: checkingReminders }" />{{ checkingReminders ? '正在检查…' : '检查提醒' }}
            </button>
          </div>
        </div>
        <p v-if="error" class="error-box" role="alert">
          {{ error }}
          <button class="text-button" @click="load">重新加载</button>
        </p>
        <div v-if="!loaded && view !== 'settings'" class="panel loading-panel">
          <RefreshCw v-if="loading" class="spin" :size="22" />
          <p>{{ loading ? "正在读取资产…" : "资产数据尚未加载" }}</p>
        </div>

        <template v-if="loaded && view === 'assets'">
          <section ref="assetPanel" class="panel assets-panel">
            <AssetToolbar
              v-if="servers.length"
              v-model="assetFilters"
              v-model:sort="assetSort"
              :servers="servers"
              :counts="inventory.counts"
              :matched="filtered.length"
              :loading="loading"
              @refresh="load"
              @reset="resetFilters"
              @open-only="openServer(filtered[0].id)"
            />
            <AssetTable
              v-if="filtered.length"
              :servers="visibleAssets"
              :next-events="nextEvents"
              :query="assetFilters.query"
              :sort="assetSort"
              @sort="sortAssets"
              @open="openServer"
              @copy="copy($event, '地址已复制')"
              @pay="openPayment"
            />
            <div v-else-if="servers.length" :class="['no-results', { 'is-complete': pricesComplete }]">
              <Check v-if="pricesComplete" :size="24" /><Search v-else :size="22" />
              <strong>{{ pricesComplete ? '在用资产费用已补齐' : '没有找到匹配的服务器' }}</strong
              ><span>{{ pricesComplete ? '当前在用服务器均已填写费用或标记为免费。' : '试试其他关键词，或清除筛选条件。' }}</span
              ><button class="button secondary" @click="resetFilters">
                {{ pricesComplete ? '查看全部服务器' : '清除筛选' }}
              </button>
            </div>
            <div v-else class="empty">
              <span class="empty-icon"><ServerIcon :size="32" /></span>
              <h3>从第一台服务器开始</h3>
              <p>手动填写或粘贴服务商信息，也可以一次导入现有表格。</p>
              <div class="button-row">
                <button class="button primary" @click="createServer"><Plus :size="16" />添加服务器</button>
                <button class="button secondary" @click="transferOpen = true"><FileSpreadsheet :size="16" />导入 CSV</button>
              </div>
            </div>
            <TablePager v-if="filtered.length" v-model:page="assetPage" :page-size="pageSize" :total="filtered.length">
              <span v-if="filtered.length <= pageSize">共 {{ filtered.length }} 台</span>
              <span v-else>{{ (assetPage - 1) * pageSize + 1 }}–{{ Math.min(assetPage * pageSize, filtered.length) }} / {{ filtered.length }} 台</span>
            </TablePager>
          </section>
        </template>
        <PortfolioSummary
          v-if="loaded && ((view === 'assets' && summaryServers.length) || (view === 'billing' && (servers.length || payments.length)))"
          :view="view"
          :filtered="summaryIsFiltered"
          :costs="summaryCosts"
          :due="dueCount"
          :paid-label="paymentPeriodLabel(billingPeriod)"
          :paid-totals="paidTotals"
          :servers="summaryServers"
          @due="showAssetSubset('due')"
          @missing="showAssetSubset('missing_price')"
        />
        <KeepAlive><BillingView
          v-if="loaded && view === 'billing'"
          :period="billingPeriod"
          @period="navigateBilling"
          :servers="servers"
          :payments="payments"
          :timezone="session.timezone"
          @open="openServer($event)"
          @pay="openPayment($event)"
        /></KeepAlive>
        <RemindersView
          v-if="loaded && view === 'reminders'"
          :month="reminderMonth"
          @month="navigateReminders"
          :events="reminderData.events"
          :payments="payments"
          :demo="session.demo"
          :deliveries="reminderData.deliveries"
          :servers="servers"
          :timezone="session.timezone"
          @open="openServer($event)"
          @pay="openPayment($event)"
        />
        <SettingsView
          v-if="view === 'settings'"
          :demo="session.demo"
          :section="settingsSection"
          @navigate="navigateSettings"
          :servers="servers"
          @open="openServer($event)"
          :timezone="session.timezone"
          :automatic-backup="session.automatic_backup"
          @password-changed="
            clearSession();
            authError = '密码已更新，请重新登录';
          "
        />
      </main>
    </div>
    <div v-if="toast" class="toast" :class="{ failed: toast.failed }" :role="toast.failed ? 'alert' : 'status'">
      <component :is="toast.failed ? AlertCircle : Check" :size="17" />{{ toast.text }}
    </div>
    <InventoryTransfer v-if="transferOpen" :filtered="filtered" :total="servers.length"
      :timezone="session.timezone" @close="transferOpen = false" @imported="imported" />
    <ServerForm v-if="formOpen" :server="editing" @saved="saved" @cancel="cancelServerForm" />
    <Modal
      v-if="selected"
      class="server-dialog"
      :title="selected.name"
      :subtitle="providerRegion(selected)"
      wide
      @close="selectedID = ''"
      ><ServerDetail
        ref="serverDetail"
        :key="selected.id"
        :server="selected"
        :events="reminderData.events.filter((event) => event.server_id === selectedID)"
        :demo="session.demo"
        :payments="payments"
        @changed="load"
        @edit="editServer"
        @pay="openPayment(selected.id)"
    /></Modal>
    <PaymentForm
      v-if="payingServer"
      :key="payingServer.id"
      :server="payingServer"
      :payments="payments"
      :refreshing="loading"
      :refresh-error="error"
      :timezone="session.timezone"
      @refresh="load"
      @saved="paymentSaved"
      @cancel="payingID = ''"
    />
    <Modal
      v-if="verificationOpen"
      title="验证你的身份"
      subtitle="读取或修改敏感信息前，请再次输入登录密码"
      @close="finishVerification(false)"
      ><form class="form-body" @submit.prevent="verify">
        <label
          >登录密码<input
            v-model="verificationPassword"
            type="password"
            autocomplete="current-password"
            required
            autofocus
            maxlength="256"
        /></label>
        <p v-if="verificationError" class="error-box" role="alert">
          {{ verificationError }}
        </p>
        <div class="form-footer">
          <button
            type="button"
            class="button secondary"
            @click="finishVerification(false)"
          >
            取消</button
          ><button class="button primary" :disabled="verificationBusy">
            {{ verificationBusy ? "正在验证…" : "验证并继续" }}
          </button>
        </div>
      </form></Modal
    >
  </div>
</template>
