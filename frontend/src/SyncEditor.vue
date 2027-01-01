<script setup lang="ts">
import { ref } from "vue";
import { FolderOpen } from "@lucide/vue";
import { call, type NodeInfo, type Summary, type Watch } from "./api";
import { t } from "./i18n";

const props = defineProps<{
  path: string;
  summary: Summary;
  folder?: NodeInfo;
  reuse?: NodeInfo[];
}>();
const emit = defineEmits<{ saved: [string]; cancel: [] }>();
type Plan = Pick<
  Watch,
  "ID" | "Name" | "Path" | "Every" | "Unit" | "Caption" | "Mirror"
>;
const error = ref(""),
  confirm = ref(false),
  saving = ref(false);
function defaults(folder?: NodeInfo): Plan {
  const id = folder?.ID || "";
  const old =
    props.summary.Watches.find((w) => w.ID === id) || props.summary.Stopped[id];
  return {
    ID: id,
    Path: props.path,
    Name: folder?.Name || props.path.split(/[\\/]/).pop() || "",
    Every: old?.Every || 1,
    Unit: old?.Unit || "h",
    Caption: old?.Caption || "",
    Mirror: old?.Mirror ?? false,
  };
}
const draft = ref(defaults(props.folder));
function choose(e: Event) {
  const id = (e.target as HTMLSelectElement).value;
  draft.value = defaults(props.reuse?.find((n) => n.ID === id));
  confirm.value = false;
  error.value = "";
}
async function save() {
  if (saving.value) return;
  saving.value = true;
  error.value = "";
  try {
    const { ID } = await call<{ ID: string }>("watch", {
      Watch: { ...draft.value, Name: draft.value.Name.trim() },
      Confirm: draft.value.Mirror && confirm.value,
    });
    emit("saved", ID);
  } catch (e) {
    error.value = (e as Error).message || String(e);
    saving.value = false;
  }
}
</script>
<template>
  <form class="sync-editor" @submit.prevent="save">
    <div class="row source">
      <FolderOpen /><span>{{ path }}</span>
    </div>
    <label class="field" v-if="reuse?.length">
      {{ t("复用同步目录") }}
      <select :value="draft.ID" @change="choose">
        <option value="">{{ t("创建新频道") }}</option>
        <option v-for="n in reuse" :key="n.ID" :value="n.ID">
          {{ n.Name }}
        </option>
      </select>
    </label>
    <label class="field">
      {{ t("频道名称") }}<input v-model="draft.Name" required autofocus />
    </label>
    <div class="row interval">
      <b>{{ t("扫描间隔") }}</b>
      <input
        :aria-label="t('扫描间隔')"
        type="number"
        min="1"
        max="60"
        required
        v-model.number="draft.Every"
      />
      <select :aria-label="t('间隔单位')" v-model="draft.Unit">
        <option v-for="unit in ['m', 'h', 'd']" :key="unit" :value="unit">
          {{ t(unit) }}
        </option>
      </select>
    </div>
    <label class="field">
      {{ t("同步文件描述") }}
      <textarea
        v-model="draft.Caption"
        rows="2"
        maxlength="1024"
        :placeholder="t('留空使用文件名，可用 {name} 插入文件名。')"
      ></textarea>
      <small>{{ t("用于新增和更新的文件，保留单独编辑的描述。") }}</small>
    </label>
    <label>
      <input type="checkbox" v-model="draft.Mirror" @change="confirm = false" />
      {{ t("将本地删除同步到云端") }}
    </label>
    <label v-if="draft.Mirror" class="warning">
      <input type="checkbox" required v-model="confirm" />
      {{ t("我确认允许删除对应的云端文件。") }}
    </label>
    <small v-if="!folder || summary.Stopped[folder.ID]">{{
      t(
        summary.Settings.Auto
          ? "托盘自动同步已开启。"
          : "托盘自动同步已关闭，可在属性中开启。",
      )
    }}</small>
    <p v-if="error" role="alert" class="error">{{ error }}</p>
    <div class="end">
      <button type="button" @click="emit('cancel')">{{ t("取消") }}</button>
      <button class="primary" :disabled="saving">{{ t("保存") }}</button>
    </div>
  </form>
</template>

<style scoped>
.source {
  padding: 10px 12px;
  background: var(--sky);
  border-radius: 8px;
  font-size: 14px;
  user-select: text;
}
.interval input,
.interval select {
  flex: 1;
}
.interval b {
  max-width: 45%;
}
</style>
