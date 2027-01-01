<script setup lang="ts">
import { ref, onMounted } from "vue";
import CraftIcon from "./CraftIcon.vue";
import {
  FolderOpen,
  Download,
  LoaderCircle,
  CheckCircle2,
  Save,
  Database,
  Timer,
  Trash2,
  RefreshCw,
} from "@lucide/vue";
import { call, tell, user, type Prefs } from "./api";
import { t } from "./i18n";
import LanguagePicker from "./LanguagePicker.vue";
const props = defineProps<{ prefs: Prefs }>();
const emit = defineEmits<{ saved: [Prefs]; import: [] }>();
const form = ref({ ...props.prefs });
const mediaReady = ref(false);
const mediaBusy = ref(true);
const mediaError = ref("");
async function checkMedia(install = false) {
  mediaBusy.value = true;
  mediaError.value = "";
  try {
    mediaReady.value = await call<boolean>("ffmpeg", {
      Mode: install ? "install" : "check",
      Confirm: install,
    });
  } catch (e) {
    mediaError.value = (e as Error).message || String(e);
  } finally {
    mediaBusy.value = false;
  }
}
onMounted(() => checkMedia());
async function browse() {
  const path = await call<string>("pick", { Mode: "folder" });
  if (path) form.value.Download = path;
}
async function save() {
  try {
    const saved = await call<Prefs>("prefs", {
      Mode: "settings",
      Settings: form.value,
    });
    emit("saved", saved);
    tell(t("设置已保存"));
  } catch (e) {
    tell(e);
  }
}
async function maintain(op: string) {
  try {
    await call(op);
    tell(t("操作完成"));
  } catch (e) {
    tell(e);
  }
}
</script>
<template>
  <form class="scroller settings" @submit.prevent="save">
    <div class="between title">
      <h3>{{ t("偏好设置") }}</h3>
      <button class="primary"><Save />{{ t("保存") }}</button>
    </div>
    <div class="box">
      <h3><CraftIcon name="download" />{{ t("界面与下载") }}</h3>
      <div class="pair download-options">
        <div class="field">
          {{ t("语言") }}
          <LanguagePicker v-model="form.Lang" />
        </div>
        <label class="field"
          >{{ t("默认下载目录")
          }}<span class="row">
            <input v-model="form.Download" readonly /><button
              type="button"
              :title="t('默认下载目录')"
              @click="browse().catch(tell)"
            >
              <FolderOpen />
            </button> </span
        ></label>
      </div>
      <div class="media-tool">
        <div>
          <b>{{ t("音视频预览") }} · FFmpeg</b>
          <small>{{
            t(
              mediaReady
                ? "可生成视频缩略图和音视频预览片段。"
                : "可选组件，从 GitHub 下载 Jellyfin FFmpeg 并校验后安装。",
            )
          }}</small>
        </div>
        <span class="badge mint" v-if="mediaReady"
          ><CheckCircle2 :size="16" />{{ t("已就绪") }}</span
        >
        <button
          v-else
          type="button"
          class="install-media"
          :disabled="mediaBusy"
          @click="checkMedia(true)"
        >
          <LoaderCircle v-if="mediaBusy" class="spin" /><Download v-else />{{
            t(mediaBusy ? "处理中…" : "安装 FFmpeg")
          }}
        </button>
      </div>
      <small role="alert" class="error" v-if="mediaError">{{
        mediaError
      }}</small>
    </div>
    <div class="box policy">
      <div class="between">
        <h3><CraftIcon name="sync" />{{ t("传输与同步") }}</h3>
        <strong class="badge mint"
          ><Timer :size="16" />{{ t("自动调速") }}</strong
        >
      </div>
      <div class="rate-copy">
        <b>{{ t("上传至少间隔 10 秒，每分钟最多 2 批。") }}</b>
        <small>{{
          t("删除至少间隔 3 秒，所有写入合计每分钟最多 4 批。")
        }}</small>
        <small>{{
          t("队列积压、批量发送或失败时，系统会自动延长间隔。")
        }}</small>
      </div>
      <div class="pair">
        <label class="field"
          >{{ t("五分钟上限（项）")
          }}<input
            v-model.number="form.WindowLimit"
            type="number"
            min="1"
            max="60"
            required
        /></label>
        <label class="field"
          >{{ t("每组文件上限")
          }}<input
            v-model.number="form.BatchSize"
            type="number"
            min="1"
            max="10"
            required
        /></label>
      </div>
      <small>{{
        t(
          "Telegram 手动上传和同步共享额度，每个文件单独计数。每组上限设为 1 可关闭分组。",
        )
      }}</small>
      <small>{{
        t("同目录同类小文件可合并，每个不超过 32 MiB，每组不超过 64 MiB。")
      }}</small>
      <div class="pair transfer-options">
        <label class="field"
          >{{ t("失败重试次数")
          }}<input
            type="number"
            v-model.number="form.Retry"
            min="0"
            max="10"
            required
        /></label>
        <label class="field"
          >{{ t("并发任务数")
          }}<input
            type="number"
            v-model.number="form.Concurrency"
            min="1"
            max="10"
            required
        /></label>
        <label class="field"
          >{{ t("单文件上限") }} (GB)<input
            type="number"
            v-model.number="form.SingleGB"
            min="0.001"
            step="any"
            max="4"
            required
        /></label>
      </div>
      <div>
        <label class="switch"
          ><input
            type="checkbox"
            v-model="form.Flat"
            aria-describedby="flat-hint"
          />
          {{ t("上传文件夹时忽略目录层级") }}</label
        >
        <small id="flat-hint"
          >{{ t("开启后，所有文件直接放入当前目录，重名文件会跳过。") }}
          <template v-if="user !== 'local'">{{
            t("开关不影响目标频道，文件始终发往当前目录所属的频道。")
          }}</template></small
        >
      </div>
      <label class="switch"
        ><input type="checkbox" v-model="form.Limit" />
        {{ t("每日上传限制") }} · UTC+8</label
      >
      <div class="pair" v-if="form.Limit">
        <label class="field"
          >{{ t("每日容量") }} (GB)<input
            type="number"
            v-model.number="form.DailyGB"
            min="0.001"
            step="any"
            required
        /></label>
        <label class="field"
          >{{ t("每日文件数")
          }}<input
            type="number"
            v-model.number="form.DailyFiles"
            min="1"
            required
        /></label>
      </div>
    </div>
    <div class="box">
      <div class="row">
        <button type="button" @click="maintain('clearCache')">
          <Trash2 />{{ t("清理缓存") }}</button
        ><button type="button" @click="maintain('reindex')">
          <RefreshCw />{{ t("重建索引") }}
        </button>
      </div>
    </div>
    <div class="box" v-if="user !== 'local'">
      <h3><CraftIcon name="transfer" />{{ t("数据迁移") }}</h3>
      <button type="button" @click="emit('import')">
        <Database />{{ t("导入旧版") }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.media-tool {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  border-top: 2px solid var(--line);
  padding-top: 16px;
  font-size: 14px;
}
.media-tool small {
  display: block;
  margin-top: 5px;
}
.media-tool button {
  flex: none;
}
</style>
