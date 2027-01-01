<script setup lang="ts">
import { version } from "../package.json";
import { computed, ref, onMounted, onBeforeUnmount, watch } from "vue";
import {
  ChevronRight,
  Cloud,
  UserRound,
  LogOut,
  Plus,
  ArrowUpRight,
  HardDriveDownload,
  Power,
  Globe,
  ShieldAlert,
  ShieldCheck,
} from "@lucide/vue";
import {
  call,
  tell,
  type Auth,
  type Summary,
  type Prefs,
  dark,
  lang,
  user,
  size,
} from "./api";
import { t } from "./i18n";
import Files from "./Files.vue";
import CraftIcon from "./CraftIcon.vue";
import TelegramLibrary from "./TelegramLibrary.vue";
import Modal from "./Modal.vue";
import Tasks from "./Tasks.vue";
import Settings from "./Settings.vue";
const props = defineProps<{ auth: Auth }>();
const emit = defineEmits<{
  account: [string, string?];
  connectScan: [];
  refreshAuth: [];
}>();
const files = ref<InstanceType<typeof Files>>();
const connected = computed(
  () => user.value !== "local" && props.auth.Info !== "offline",
);
const savingSession = ref(false);
async function retrySave() {
  if (savingSession.value) return;
  savingSession.value = true;
  try {
    await call("retrySave");
    emit("refreshAuth");
    tell(t("登录会话已保存，下次启动将自动连接。"));
  } catch {
    tell(t("请解锁系统钥匙串，并检查数据目录的写入权限。"));
  } finally {
    savingSession.value = false;
  }
}
const links = [
  ["我的文件", "files"],
  ["传输任务", "transfer"],
  ["设置", "settings"],
  ["关于", "about"],
] as const;
const page = ref(0),
  info = ref<Summary>(),
  modal = ref(""),
  offset = ref(0),
  file = ref(""),
  prefs = ref(false);
const importError = ref("");
const report = ref<{
  Files: number;
  Directories: number;
  History: number;
  Bytes: number;
  New: number;
}>();
let timer = 0,
  first = true;
let refreshTurn = 0;
let loadedOffset = -1;
async function refresh() {
  const turn = ++refreshTurn;
  const jobs = page.value === 1;
  const start = offset.value;
  const previous = info.value;
  try {
    const v = await call<Summary>("summary", {
      Mode: jobs ? "jobs" : "",
      Offset: start,
      JobRev: jobs && start === loadedOffset ? previous?.JobRev : 0,
    });
    if (turn !== refreshTurn) return;
    if (v.JobsUnchanged && previous) {
      v.Jobs = previous.Jobs;
      for (const job of v.Jobs) {
        if (job.Status === "running") job.Progress = v.JobProgress[job.ID] ?? 0;
      }
    }
    loadedOffset = jobs ? start : -1;
    info.value = v;
    if (first) {
      first = false;
      if (!localStorage.getItem("prefs-" + user.value)) {
        v.Settings.Theme = dark.value ? "dark" : "light";
        v.Settings.Lang = lang.value;
        await save(v.Settings);
      } else {
        lang.value = v.Settings.Lang;
        dark.value = v.Settings.Theme === "dark";
      }
    }
  } catch (e) {
    tell(e);
  }
}
async function save(p: Prefs) {
  try {
    await call("prefs", { Settings: p });
    await saved(p);
  } catch (e) {
    tell(e);
  }
}
async function saved(p: Prefs) {
  localStorage.setItem("prefs-" + user.value, "1");
  lang.value = p.Lang;
  dark.value = p.Theme === "dark";
  await refresh();
}
function openScan() {
  modal.value = "扫描 Telegram";
}
defineExpose({ openScan });
function openLinked(id: string) {
  modal.value = "";
  files.value?.openDir(id);
  refresh();
}
function go(n: number) {
  if (links[n][1] === "about") {
    modal.value = "关于";
    return;
  }
  page.value = n;
  offset.value = 0;
  refresh();
}
async function legacy(confirm: boolean) {
  importError.value = "";
  try {
    if (!confirm) {
      file.value = await call<string>("pick", { Mode: "database" });
      if (!file.value) return;
    }
    report.value = await call("import", {
      Path: file.value,
      Mode: prefs.value ? "prefs" : "",
      Confirm: confirm,
    });
    if (confirm) {
      modal.value = "";
      await refresh();
      if (info.value) await saved(info.value.Settings);
      go(0);
      tell(t("导入完成"));
    } else modal.value = "导入旧版";
  } catch (e) {
    if (confirm) importError.value = (e as Error).message || String(e);
    else tell(e);
  }
}
watch(offset, refresh);
onMounted(() => {
  refresh();
  timer = window.setInterval(refresh, 1200);
});
onBeforeUnmount(() => {
  refreshTurn++;
  clearInterval(timer);
});
</script>
<template>
  <div class="app" v-if="info">
    <aside>
      <div class="brand"><img src="/cc.png" alt="" />CraftCloud</div>
      <nav>
        <button
          v-for="([label, icon], i) in links"
          :key="i"
          :class="{ chosen: i === page }"
          :aria-current="i === page ? 'page' : undefined"
          :title="t(label)"
          @click="go(i)"
        >
          <CraftIcon :name="icon" /><span class="cut">{{ t(label) }}</span
          ><b v-if="i === 1 && info.Active" class="badge">{{ info.Active }}</b>
        </button>
      </nav>
      <div class="push"></div>
      <div class="meter">
        <div class="between">
          <strong>{{ t("今日上传") }}</strong><CraftIcon name="upload" />
        </div>
        <div class="bar">
          <i
            :style="{
              width: info.Settings.Limit
                ? Math.min(
                    (info.Today / (info.Settings.DailyGB * 1073741824)) * 100,
                    100,
                  ) + '%'
                : '0%',
            }"
          ></i>
        </div>
        <div>
          {{ size(info.Today) }} /
          {{ info.Settings.Limit ? info.Settings.DailyGB + " GB" : "∞" }}
        </div>
        <small
          >{{ info.Count }} /
          {{ info.Settings.Limit ? info.Settings.DailyFiles : "∞" }}
          {{ t("个文件") }}</small
        >
      </div>
      <button class="profile" @click="modal = '账号'">
        <span class="avatar"><CraftIcon name="profile" /></span
        ><span class="cut"
          >{{ user === "local" ? t("本地模式") : auth.Profile.Name
          }}<small>{{
            user === "local" ? t("仅此设备") : "Telegram"
          }}</small></span
        ><ChevronRight />
      </button>
    </aside>
    <main class="desk">
      <header class="desk-top between">
        <h2>{{ t(links[page][0]) }}</h2>
        <button
          v-if="page === 0"
          class="primary scan-telegram"
          :disabled="info.Recall.State === 'scanning'"
          @click="openScan"
        >
          <CraftIcon name="plane" />{{ t("扫描 Telegram") }}
        </button>
        <div class="row">
          <button
            v-if="auth.Info === 'offline'"
            class="primary"
            @click="emit('account', 'switch', user)"
          >
            {{ t("离线浏览") }} · {{ t("重新连接") }}</button
          ><span v-else class="mode"
            ><span class="status-dot"></span
            >{{ user === "local" ? t("本地模式") : "Telegram" }}</span
          >
          <button
            class="square theme-button"
            :title="t('主题')"
            :aria-pressed="dark"
            @click="
              save({ ...info.Settings, Theme: dark ? 'light' : 'dark' }).catch(
                tell,
              )
            "
          >
            <CraftIcon :name="dark ? 'sun' : 'moon'" />
          </button>
        </div>
      </header>
      <div
        v-if="connected && !auth.Profile.Saved"
        class="warning session-warning"
        role="alert"
      >
        <ShieldAlert />
        <span>{{ t("登录会话未保存，退出应用后可能需要重新扫码。") }}</span>
        <button :disabled="savingSession" @click="retrySave">
          {{ t("重试保存") }}
        </button>
      </div>
      <div class="content">
        <Files
          ref="files"
          :offline="auth.Info === 'offline'"
          v-show="page === 0"
          :visible="page === 0 && !modal"
          :summary="info"
          @refresh="refresh"
          @save="save"
        />
        <Tasks
          v-if="page === 1"
          :summary="info"
          v-model:offset="offset"
          @refresh="refresh"
        />
        <Settings
          v-if="page === 2"
          :prefs="info.Settings"
          @saved="saved"
          @import="legacy(false)"
        />
      </div>
      <footer class="desk-foot">
        <span
          ><Cloud />{{ t("文件总量") }} <b>{{ size(info.Total) }}</b></span
        ><span
          ><HardDriveDownload />{{ t("本次下载") }}
          <b>{{ size(info.Downloaded) }}</b></span
        ><span class="push"></span><span>v{{ version }}</span>
      </footer>
    </main>
    <Modal
      v-if="modal"
      :title="t(modal)"
      :wide="modal === '扫描 Telegram' && connected"
      @close="modal = ''"
    >
      <template v-if="modal === '扫描 Telegram'">
        <TelegramLibrary
          v-if="connected"
          @open="openLinked"
          @close="modal = ''"
        />
        <template v-else>
          <p>
            {{
              t(
                user === "local"
                  ? "当前是本地模式。连接 Telegram 后即可扫描已加入的群组和频道，本地文件不会自动上传。"
                  : "当前正在离线浏览。重新连接 Telegram 后即可扫描群组和频道。",
              )
            }}
          </p>
          <div class="end">
            <button @click="modal = ''">{{ t("取消") }}</button>
            <button class="primary connect-scan" @click="emit('connectScan')">
              {{ t(user === "local" ? "连接 Telegram" : "重新连接")
              }}<ChevronRight />
            </button>
          </div>
        </template>
      </template>
      <template v-if="modal === '账号'">
        <div v-if="user === 'local'" class="banner">
          {{ t("文件仅保存在本机，不会发送到 Telegram。") }}
        </div>
        <div v-else class="props">
          <b>Telegram ID</b><span>{{ user }}</span
          ><b>API ID</b><span>{{ auth.Profile.API }}</span
          ><b>API Hash</b><span>••••••••</span><b>{{ t("用户名") }}</b
          ><span>{{ auth.Profile.Username }}</span
          ><b>{{ t("手机号") }}</b
          ><span>{{ auth.Profile.Phone }}</span>
        </div>
        <p v-if="connected && auth.Profile.Saved" class="row">
          <ShieldCheck />{{ t("登录会话已保存，下次启动将自动连接。") }}
        </p>
        <p class="error" v-else-if="connected">
          {{ t("请解锁系统钥匙串，并检查数据目录的写入权限。") }}
        </p>
        <button
          v-for="a of Object.values(auth.Accounts).filter((a) => a.ID !== user)"
          @click="emit('account', 'switch', a.ID)"
        >
          <UserRound />{{ a.ID === "local" ? t("本地模式") : a.Name
          }}<ChevronRight />
        </button>
        <button class="primary" @click="emit('account', 'add')">
          <Plus />{{ t("添加账号") }}
        </button>
        <button @click="modal = '退出登录'">
          <LogOut />{{ t("退出登录") }}
        </button>
        <button @click="modal = '退出应用'">
          <Power />{{ t("退出应用") }}
        </button>
      </template>
      <template v-if="modal === '关于'">
        <div class="brand"><img src="/cc.png" alt="" />CraftCloud</div>
        <p>v{{ version }} · MIT</p>
        <p>Go · Wails v3 · Vue 3 · TypeScript · gotd/td · SQLite · FFmpeg</p>
        <div class="row">
          <button @click="call('link', { ID: 'repo' }).catch(tell)">
            GitHub<ArrowUpRight /></button
          ><button @click="call('link', { ID: 'web' }).catch(tell)">
            <Globe />{{ t("项目主页") }}
          </button>
        </div>
      </template>
      <template v-if="modal === '退出应用' || modal === '退出登录'">
        <p v-if="user !== 'local' && modal === '退出登录'" class="error">
          {{ t("将移除本机登录凭据，下次需要重新扫码。") }}
        </p>
        <p v-else-if="connected && !auth.Profile.Saved" class="error">
          {{ t("登录会话未保存，退出应用后可能需要重新扫码。") }}
        </p>
        <p v-else-if="connected">
          {{ t("登录会话已保存，下次启动将自动连接。") }}
        </p>
        <p>{{ t("运行中的任务将中断，已保存的文件会保留。") }}</p>
        <button
          class="danger"
          @click="
            modal === '退出应用' ? call('quit') : emit('account', 'logout')
          "
        >
          {{ t("确认") }}
        </button>
      </template>
      <template v-if="modal === '导入旧版' && report">
        <div class="banner">
          <ShieldAlert />{{ t("只读导入，旧版自动同步保持关闭。") }}
        </div>
        <p>
          {{ report.Directories }} {{ t("文件夹") }} · {{ report.Files }}
          {{ t("个文件") }} · {{ size(report.Bytes) }} · {{ t("任务记录") }}
          {{ report.History }}
        </p>
        <label
          ><input type="checkbox" v-model="prefs" />
          {{ t("同时导入旧版配置") }}</label
        >
        <p class="error" v-if="importError">{{ importError }}</p>
        <button class="primary" @click="legacy(true)">
          {{ t("确认") }} · {{ report.New }}
        </button>
      </template>
    </Modal>
  </div>
</template>
