<script setup lang="ts">
import { reactive, ref } from "vue";
import { ArrowRight, CalendarDays, Check, LockKeyhole, Server } from "@lucide/vue";
import { getSession, message, request } from "../api";
import type { Session } from "../models";

const props = defineProps<{ session: Session; notice: string }>();
const emit = defineEmits<{ authenticated: [session: Session] }>();
const auth = reactive({ username: props.session.demo ? "demo" : "", password: "", confirmation: "", setupToken: "" });
const busy = ref(false);
const error = ref(props.notice);

async function signIn() {
  busy.value = true;
  error.value = "";
  try {
    if (!props.session.initialized && auth.password !== auth.confirmation)
      throw new Error("两次密码不一致");
    await request(props.session.initialized ? "/login" : "/setup", "POST", {
      username: auth.username,
      password: auth.password,
      ...(!props.session.initialized ? { setup_token: auth.setupToken.trim() } : {}),
    });
    auth.password = auth.confirmation = auth.setupToken = "";
    emit("authenticated", await getSession());
  } catch (err) {
    error.value = message(err);
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="auth-screen">
    <section class="intro" aria-label="ServeGo 简介">
      <div>
        <h1>管好每台 VPS 的<br />付款日和到期日</h1>
        <p>跨服务商查配置，按原币核对每笔实付。<br />一份保存在自己服务器上的续费台账。</p>
        <div class="illustration" aria-hidden="true">
          <div class="sample-title"><Server :size="19" />edge-tokyo<small>示例账期</small></div>
          <div class="sample-event"><span class="paid"><Check :size="15" /></span>已登记付款<b>11 月 28 日</b></div>
          <div class="sample-event"><span><CalendarDays :size="15" /></span>服务到期<b>12 月 01 日</b></div>
        </div>
      </div>
    </section>
    <div class="auth-content">
      <form @submit.prevent="signIn">
        <div class="brand"><img src="/servego.svg" class="brand-mark" alt="" /><strong>ServeGo</strong></div>
        <h2>{{ session.demo ? "试用 ServeGo" : session.initialized ? "登录台账" : "创建管理员" }}</h2>
        <p v-if="session.demo">输入终端显示的临时密码即可试用。请只用虚构信息，关闭进程后数据会清空。</p>
        <p v-else-if="session.initialized">使用管理员账号查看资产、账单和续费提醒。</p>
        <p v-else>输入运行 <code>servego init</code> 时显示的一次性码，为此实例设置唯一管理员。</p>
        <label v-if="!session.initialized">初始化码
          <input v-model="auth.setupToken" type="password" required minlength="43" maxlength="43" autocomplete="off"
            placeholder="粘贴终端中的一次性初始化码" />
        </label>
        <label>用户名
          <input v-model="auth.username" required minlength="2" maxlength="64" :readonly="session.demo"
            autocomplete="username" placeholder="输入管理员用户名" />
        </label>
        <label>{{ session.demo ? "临时密码" : "登录密码" }}
          <input v-model="auth.password" type="password" required :minlength="session.initialized ? undefined : 12"
            maxlength="256" :autocomplete="session.initialized ? 'current-password' : 'new-password'"
            :placeholder="session.demo ? '粘贴终端中的临时密码' : session.initialized ? '输入登录密码' : '至少 12 位，建议使用长密码'" />
        </label>
        <label v-if="!session.initialized">确认密码
          <input v-model="auth.confirmation" type="password" required minlength="12" maxlength="256"
            autocomplete="new-password" placeholder="再次输入登录密码" />
        </label>
        <p v-if="error" class="error-box" role="alert">{{ error }}</p>
        <button class="button primary auth-submit" :disabled="busy">
          {{ busy ? "正在验证…" : session.demo ? "进入试用台账" : session.initialized ? "登录" : "创建管理员" }}
          <ArrowRight :size="17" />
        </button>
        <p class="auth-note"><LockKeyhole :size="14" />{{ session.demo ? "本机试用 · 独立内存数据库" : "建议通过私有网络与 HTTPS 访问" }}</p>
      </form>
    </div>
  </div>
</template>

<style scoped>
.auth-screen { display: grid; grid-template-columns: 46% 1fr; min-height: 100dvh; background: #fff; }
.intro, .auth-content { display: grid; align-items: center; justify-items: center; padding: 48px 12%; }
.intro {
  background-color: #103936;
  background-image: radial-gradient(#c3efe21c 0.8px, transparent 0.8px);
  background-size: 20px 20px;
  color: white;
}
.intro > div { width: min(100%, 422px); }
.intro h1 { font-size: clamp(29px, 3vw, 44px); line-height: 1.38; letter-spacing: 0; }
.intro p { line-height: 1.95; color: #c0d9d4; margin: 24px 0 52px; }
.illustration {
  padding: 22px 26px 26px; border: 1px solid #35635e; border-radius: 16px;
  background: #174541; box-shadow: 0 18px 35px #061f1b40;
}
.sample-title, .sample-event { display: flex; align-items: center; gap: 12px; }
.sample-title { font-size: 17px; font-weight: 600; padding-bottom: 19px; border-bottom: 1px solid #38625e; }
.sample-title small { margin-left: auto; font-size: 12px; font-weight: 400; color: #b9d9cf; }
.sample-event { margin-top: 19px; position: relative; color: #dcece8; font-size: 13px; }
.sample-event span { display: grid; place-items: center; width: 28px; height: 28px; border-radius: 50%; background: #315e57; }
.sample-event span.paid { background: #97e4c8; color: #103936; }
.sample-event:last-child::before { content: ""; position: absolute; bottom: 28px; left: 13px; height: 19px; width: 1px; background: #5b8a7e; }
.sample-event b { margin-left: auto; font-variant-numeric: tabular-nums; font-weight: 550; }
form { width: min(100%, 368px); }
.brand { padding: 0; margin-bottom: 38px; }
.brand strong { font-size: 23px; }
h2 { font-size: 26px; margin-bottom: 12px; }
form > p { font-size: 13px; color: #59697a; line-height: 1.8; margin: 0 0 24px; }
form > label { margin-top: 18px; font-size: 13px; color: #39495b; }
form > label > input { padding: 12px; font-size: 14px; }
input[readonly] { background: #f5f8f8; }
form > .error-box { color: #9c4238; margin: 18px 0 0; }
.auth-submit { width: 100%; justify-content: space-between; padding: 13px 16px; margin-top: 26px; font-size: 14px; }
form > .auth-note { display: flex; align-items: center; justify-content: center; gap: 7px; margin: 17px 0 0; font-size: 12px; }
@media (max-width: 920px) {
  .intro, .auth-content { padding-inline: 8%; }
  .illustration { padding: 18px; }
}
@media (max-width: 740px) {
  .auth-screen { display: flex; }
  .intro { display: none; }
  .auth-content { width: 100%; }
}
@media (max-height: 760px) {
  .auth-content { padding-block: 22px; }
  .brand { margin-bottom: 24px; }
  form > p { margin-bottom: 16px; }
  form > label { margin-top: 12px; }
  form > label > input { padding-block: 10px; }
  .auth-submit { margin-top: 20px; }
}
</style>
