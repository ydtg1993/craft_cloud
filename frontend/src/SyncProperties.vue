<script setup lang="ts">
import { computed, ref } from "vue";
import {
  ArrowUpRight,
  FolderOpen,
  PenLine,
  Play,
  Square,
  Unlink,
  RotateCw,
} from "@lucide/vue";
import {
  call,
  size,
  stamp,
  user,
  type NodeInfo,
  type Prefs,
  type Summary,
} from "./api";
import { t } from "./i18n";
import FileArt from "./FileArt.vue";
import Modal from "./Modal.vue";
import Pacing from "./Pacing.vue";
import SyncEditor from "./SyncEditor.vue";

const props = defineProps<{
  folder: NodeInfo;
  summary: Summary;
  offline: boolean;
}>();
const emit = defineEmits<{ refresh: []; save: [Prefs] }>();
const active = computed(() =>
  props.summary.Watches.find((w) => w.ID === props.folder.ID),
);
const record = computed(
  () => active.value || props.summary.Stopped[props.folder.ID],
);
const path = computed(() => record.value?.Path || props.folder.Local || "");
const state = computed(() =>
  !active.value
    ? "stopped"
    : active.value.Running
      ? "scanning"
      : !props.folder.Chat
        ? "binding"
        : active.value.State,
);
const deletion = ref<{ scope: string; text: string }>();
const dialog = ref(""),
  error = ref(""),
  sending = ref(false),
  source = ref("");
const remaining = computed(() => {
  const s = Math.max(0, active.value?.Remaining || 0);
  return [Math.floor(s / 3600), Math.floor(s / 60) % 60, s % 60]
    .map((x) => String(x).padStart(2, "0"))
    .join(":");
});
async function run(fn: () => Promise<unknown>) {
  if (sending.value) return;
  sending.value = true;
  error.value = "";
  try {
    await fn();
  } catch (e) {
    error.value = (e as Error).message || String(e);
  } finally {
    sending.value = false;
  }
}
function edit() {
  run(async () => {
    source.value =
      path.value || (await call<string>("pick", { Mode: "folder" }));
    if (source.value) dialog.value = active.value ? "编辑" : "恢复监视";
  });
}
function action(op: "scan" | "cancelScan" | "unwatch", confirmed = false) {
  if (
    !confirmed &&
    (op === "unwatch" ||
      (op === "scan" &&
        active.value?.Mirror &&
        active.value.NeedsConfirmation &&
        active.value.Error.startsWith("确认删除")))
  ) {
    deletion.value =
      op === "scan" && active.value
        ? { scope: active.value.Batch, text: active.value.Error }
        : undefined;
    dialog.value = op === "scan" ? "确认删除" : "停止监视";
    error.value = "";
    return;
  }
  run(async () => {
    await call(op, {
      ID: props.folder.ID,
      Confirm: confirmed,
      Scope: confirmed && op === "scan" ? deletion.value?.scope : undefined,
    });
    changed();
  });
}
function changed() {
  dialog.value = "";
  error.value = "";
  emit("refresh");
}
</script>
<template>
  <section class="sync-properties">
    <div class="row sync-heading">
      <FileArt kind="sync" compact />
      <div>
        <h3 :title="folder.Name" class="cut">{{ folder.Name }}</h3>
        <small v-if="record"
          >{{ record.Count }} {{ t("个文件") }} ·
          {{ size(record.Bytes) }}</small
        >
      </div>
      <span class="badge" :class="state">{{ t(state) }}</span>
    </div>
    <button
      v-if="path"
      class="plain sync-path"
      :title="path"
      @click="run(() => call('openFolder', { Path: path }))"
    >
      <FolderOpen /><span>{{ path }}</span>
    </button>
    <div class="row sync-actions" v-if="!offline">
      <template v-if="active">
        <button
          class="primary sync-now"
          :disabled="sending || !folder.Chat"
          @click="action(active.Running ? 'cancelScan' : 'scan')"
        >
          <Square v-if="active.Running" /><Play v-else />{{
            t(active.Running ? "取消" : "立即同步")
          }}
        </button>
        <button
          class="sync-edit"
          :disabled="sending || active.Running"
          @click="edit"
        >
          <PenLine />{{ t("编辑") }}
        </button>
        <button
          class="plain sync-stop"
          :disabled="sending || active.Running"
          @click="action('unwatch')"
        >
          <Unlink />{{ t("停止监视") }}
        </button>
      </template>
      <button
        v-else
        class="primary sync-resume"
        :disabled="sending"
        @click="edit"
      >
        <RotateCw />{{ t("恢复监视") }}
      </button>
      <button
        v-if="user !== 'local' && folder.Chat"
        class="plain"
        @click="run(() => call('channel', { ID: folder.Chat }))"
      >
        <ArrowUpRight />{{ t("打开频道") }}
      </button>
    </div>
    <div class="sync-performance" v-if="record?.Total">
      <div class="between">
        <small>{{ t("同步进度") }}</small><b
          >{{ record.Done }} / {{ record.Total }}</b
        >
      </div>
      <div class="bar">
        <i
          :style="{
            width: Math.min(100, (100 * record.Done) / record.Total) + '%',
          }"
        ></i>
      </div>
    </div>
    <p v-if="record?.Error" class="error">{{ record.Error }}</p>
    <small v-if="active?.State === 'queued' && !offline">{{
      t("立即同步或停止监视会取消此目录尚未提交的自动任务。")
    }}</small>
    <p v-if="error" role="alert" class="error">{{ error }}</p>
    <div class="props sync-values" v-if="record?.Every">
      <b>{{ t("上次同步") }}</b><span>{{ stamp(record.Last) }}</span>
      <b>{{ t("扫描间隔") }}</b><span
        >{{ record.Every }} {{ t(record.Unit) }}</span
      >
      <template v-if="active && summary.Settings.Auto">
        <b>{{ t("剩余倒计时") }}</b><span>{{ remaining }}</span>
      </template>
      <b>{{ t("同步文件描述") }}</b><span>{{
        record.Caption || t("跟随文件名")
      }}</span>
      <b>{{ t("本地删除时") }}</b><span>{{
        t(record.Mirror ? "将本地删除同步到云端" : "保留同步副本")
      }}</span>
    </div>
    <template v-else-if="record">
      <div class="props sync-values" v-if="record.LastJob">
        <b>{{ t("最近同步任务") }}</b><span>{{ stamp(record.LastJob) }}</span>
      </div>
      <small>{{ t("旧版本未保留监视设置，恢复时请重新配置。") }}</small>
    </template>
    <div v-if="active" class="sync-policy">
      <label class="switch">
        <input
          type="checkbox"
          :checked="summary.Settings.Auto"
          :disabled="offline"
          aria-describedby="sync-scope"
          @change="
            emit('save', { ...summary.Settings, Auto: !summary.Settings.Auto })
          "
        />
        {{ t("托盘自动同步") }}
      </label>
      <small id="sync-scope"
        >{{ t("适用于当前账号的所有同步文件夹。") }}{{ " "
        }}{{ t("窗口关闭到托盘后开始倒计时，恢复窗口时暂停。") }}</small
      >
    </div>
    <Pacing
      v-if="active && !offline"
      :summary="summary"
      @refresh="emit('refresh')"
    />
  </section>
  <Modal
    v-if="dialog"
    :title="t(dialog)"
    @close="
      dialog = '';
      error = '';
    "
  >
    <template v-if="dialog === '停止监视' || dialog === '确认删除'">
      <b class="cut">{{ folder.Name }}</b>
      <p>
        {{
          dialog === "确认删除"
            ? deletion?.text
            : t("保留本地文件、云端副本及目录记录。")
        }}
      </p>
      <div class="end">
        <button
          @click="
            dialog = '';
            error = '';
          "
        >
          {{ t("取消") }}
        </button>
        <button
          class="danger"
          :disabled="sending"
          @click="action(dialog === '停止监视' ? 'unwatch' : 'scan', true)"
        >
          {{ t("确认") }}
        </button>
      </div>
      <p v-if="error" class="error">{{ error }}</p>
    </template>
    <SyncEditor
      v-else
      :folder="folder"
      :summary="summary"
      :path="source"
      @saved="changed"
      @cancel="dialog = ''"
    />
  </Modal>
</template>
<style scoped>
.sync-properties {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 14px;
}
.sync-heading > div {
  min-width: 0;
}
.sync-heading :deep(.file-symbol) {
  width: 46px;
  height: 46px;
  flex: none;
}
.sync-heading h3 {
  font-size: 19px;
  user-select: text;
}
.badge.stopped {
  background: #e6e5e3;
}
button.sync-path {
  color: var(--link);
  background: var(--inset);
  padding: 10px 12px;
  justify-content: flex-start;
  white-space: normal;
  text-align: left;
  overflow-wrap: anywhere;
}
.sync-path span {
  user-select: text;
}
.sync-actions {
  flex-wrap: wrap;
}
.sync-performance {
  font-size: 13px;
}
.sync-performance .bar {
  margin: 6px 0 0;
}
.sync-values {
  font-size: 14px;
  gap: 9px;
  grid-template-columns: minmax(96px, 30%) minmax(0, 1fr);
}
.sync-values b {
  color: var(--sub);
}
.sync-policy {
  display: grid;
  gap: 6px;
  padding: 13px 15px;
  background: var(--sky);
  border-radius: 10px;
}
.sync-policy small {
  line-height: 1.5;
}
</style>
