<script setup lang="ts">
import { version } from "../package.json";
import { nextTick, ref, watch, onMounted, onBeforeUnmount } from "vue";
import {
  ArrowRight,
  Check,
  Eye,
  EyeOff,
  QrCode,
  LoaderCircle,
  CloudOff,
  ShieldCheck,
  X,
} from "@lucide/vue";
import { type Auth, call, native, notice, dark, lang, user } from "./api";
import { t } from "./i18n";
import LanguagePicker from "./LanguagePicker.vue";
import CloudArt from "./CloudArt.vue";
import CredentialLink from "./CredentialLink.vue";
import CraftIcon from "./CraftIcon.vue";
import Workspace from "./Workspace.vue";
const workspace = ref<InstanceType<typeof Workspace>>();
let resumeScan = false;
function connectForScan() {
  resumeScan = true;
  return user.value === "local" ? change("add") : change("switch", user.value);
}
const auth = ref<Auth>(),
  api = ref(""),
  hash = ref(""),
  pass = ref(""),
  show = ref(false),
  busy = ref(false),
  problem = ref("");
let interval = 0,
  checking = false;
watch(
  [lang, dark],
  () => {
    document.documentElement.lang = lang.value;
    document.documentElement.classList.toggle("dark", dark.value);
    localStorage.setItem("lang", lang.value);
    localStorage.setItem("theme", dark.value ? "dark" : "light");
  },
  { immediate: true },
);
// Keep client-side window decorations in sync, including at startup and account changes.
watch(
  dark,
  async (enabled) => {
    try {
      const { Events } = await native();
      await Events.Emit("craftcloud:dark", enabled);
    } catch {
      // Browser previews have no desktop runtime.
    }
  },
  { immediate: true },
);
async function poll() {
  if (checking) return;
  checking = true;
  try {
    const a = await call<Auth>("auth");
    if (a.State === "ready" && a.Profile.ID !== user.value) {
      hash.value = "";
      pass.value = "";
      problem.value = "";
    }
    user.value = a.State === "ready" ? a.Profile.ID : "";
    auth.value = a;
    if (
      resumeScan &&
      a.State === "ready" &&
      a.Profile.ID !== "local" &&
      a.Info !== "offline"
    ) {
      resumeScan = false;
      await nextTick();
      workspace.value?.openScan();
    }
  } catch (e) {
    if (!import.meta.env.DEV) problem.value = String(e);
  } finally {
    checking = false;
  }
}
async function change(op: string, id = "") {
  if (busy.value) return;
  if (["cancelLogin", "local", "offline", "logout"].includes(op))
    resumeScan = false;
  busy.value = true;
  problem.value = "";
  try {
    await call(op, {
      ID: id,
      Session: op === "logout" ? auth.value?.Session : undefined,
      Name: api.value,
      Text: op === "password" ? pass.value : op === "login" ? hash.value : "",
    });
    pass.value = "";
    if (op === "cancelLogin" || op === "logout") hash.value = "";
    await poll();
  } catch (e) {
    resumeScan = false;
    problem.value =
      import.meta.env.DEV && !auth.value
        ? "请在 CraftCloud 桌面窗口中使用此功能"
        : String((e as Error).message || e);
  } finally {
    busy.value = false;
  }
}
onMounted(() => {
  poll();
  interval = window.setInterval(poll, 1200);
});
onBeforeUnmount(() => clearInterval(interval));
</script>
<template>
  <Workspace
    ref="workspace"
    @connect-scan="connectForScan"
    @refresh-auth="poll"
    v-if="auth?.State === 'ready'"
    :key="auth.Session"
    :auth="auth"
    @account="change"
  />
  <main v-else class="gate dot">
    <header class="gate-top">
      <div class="brand"><img src="/cc.png" alt="" />CraftCloud</div>
      <div class="row">
        <LanguagePicker v-model="lang" />
        <button
          class="square theme-button"
          :title="t('主题')"
          :aria-pressed="dark"
          @click="dark = !dark"
        >
          <CraftIcon :name="dark ? 'sun' : 'moon'" />
        </button>
      </div>
    </header>
    <div class="gate-center">
      <section class="passport">
        <div class="illustration">
          <div class="art-grid"></div>
          <CloudArt />
          <div class="slogan">
            <h1>{{ t("你的私人云盘") }}</h1>
            <p>{{ t("存储、预览、同步，一处搞定。") }}</p>
          </div>
        </div>
        <div class="signin">
          <template v-if="auth?.State === 'restoring'">
            <h2 class="row">
              <LoaderCircle class="spin" />{{ t("正在恢复登录…") }}
            </h2>
            <button class="restore-action" @click="change('cancelLogin')">
              {{ t("取消") }}
            </button>
          </template>
          <template v-else-if="auth?.State === 'restoreError'">
            <h2>{{ t("暂时无法恢复登录") }}</h2>
            <p class="error">{{ problem || auth.Info }}</p>
            <p>{{ t("点击已保存的账号重试，或先离线浏览。") }}</p>
            <button class="restore-action" @click="change('add')">
              {{ t("重新登录") }}
            </button>
          </template>
          <template
            v-else-if="auth?.State === 'qr' || auth?.State === 'connecting'"
          >
            <h2>{{ t("扫码登录") }}</h2>
            <p>{{ t("打开 Telegram，进入设置 → 设备 → 连接桌面设备。") }}</p>
            <div class="qr">
              <img
                v-if="auth.State === 'qr'"
                :src="auth.Info"
                alt="QR"
              /><LoaderCircle v-else class="spin" />
            </div>
            <button @click="change('cancelLogin')">{{ t("取消") }}</button>
          </template>
          <form
            v-else-if="auth?.State === 'password'"
            @submit.prevent="change('password')"
          >
            <h2>{{ t("两步验证") }}</h2>
            <input
              type="password"
              v-model="pass"
              required
              :placeholder="t('密码')"
            />
            <p class="error">{{ auth.Info }}</p>
            <button class="primary" :disabled="busy">{{ t("确认") }}</button>
            <button type="button" @click="change('cancelLogin')">
              {{ t("取消") }}
            </button>
          </form>
          <form v-else @submit.prevent="change('login')">
            <h2>{{ t("连接 Telegram") }}</h2>
            <p class="sub">{{ t("输入应用凭据，生成登录二维码。") }}</p>
            <label class="field"
              >API ID<input
                required
                inputmode="numeric"
                autocomplete="off"
                pattern="[0-9]+"
                :placeholder="t('请输入') + ' API ID'"
                v-model.trim="api"
            /></label>
            <label class="field"
              >API Hash
              <div class="inside">
                <input
                  required
                  :type="show ? 'text' : 'password'"
                  autocomplete="off"
                  minlength="32"
                  maxlength="32"
                  :placeholder="t('请输入') + ' API Hash'"
                  v-model.trim="hash"
                />
                <button
                  type="button"
                  class="plain"
                  :title="t('显示密码')"
                  @click="show = !show"
                >
                  <EyeOff v-if="show" /><Eye v-else />
                </button>
              </div>
            </label>
            <CredentialLink />
            <p v-if="auth?.State === 'error' || problem" class="error">
              {{ problem || auth?.Info }}
            </p>
            <button class="primary submit" :disabled="busy">
              <QrCode />{{ t("生成二维码") }}<ArrowRight />
            </button>
            <button
              type="button"
              class="plain local"
              :disabled="busy"
              @click="change('local')"
            >
              <CloudOff :size="17" />{{ t("使用本地模式") }}
            </button>
          </form>
          <div
            class="accounts"
            v-if="
              auth?.Accounts &&
              auth.State !== 'restoring' &&
              Object.keys(auth.Accounts).some((id) => id !== 'local')
            "
          >
            <div
              class="row"
              v-for="a in Object.values(auth.Accounts).filter(
                (a) => a.ID !== 'local',
              )"
              :key="a.ID"
            >
              <button type="button" @click="change('switch', a.ID)">
                <Check />{{ a.Name }}</button
              ><button type="button" @click="change('offline', a.ID)">
                <CloudOff />{{ t("离线浏览") }}
              </button>
            </div>
          </div>
        </div>
      </section>
    </div>
    <footer class="gate-foot">
      <span><ShieldCheck :size="17" />{{ t("登录凭据仅保存在本机") }}</span
      ><span>CRAFTCLOUD &nbsp; / &nbsp; v{{ version }}</span>
    </footer>
  </main>
  <div class="toast" v-if="notice" role="status">
    {{ notice }}<button class="plain" @click="notice = ''"><X /></button>
  </div>
</template>
