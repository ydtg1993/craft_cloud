<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { ArrowRight, LoaderCircle, RefreshCw, Search } from "@lucide/vue";
import { call, user } from "./api";
import { t } from "./i18n";
import FileArt from "./FileArt.vue";

type Conversation = {
  Title: string;
  Chat: string;
  Kind: "channel" | "group" | "supergroup";
  Bound: string;
  Protected: boolean;
  CanUpload: boolean;
};
const emit = defineEmits<{ open: [id: string]; close: [] }>();
const account = user.value;
const loading = ref(false),
  saving = ref(false),
  error = ref("");
const rows = ref<Conversation[]>([]),
  selected = ref<string[]>([]);
const search = ref(""),
  category = ref("全部");
const filtered = computed(() => {
  const key = search.value.trim().toLowerCase();
  const byID = (r: Conversation) => {
    if (key.startsWith("-")) {
      return (
        (r.Kind === "group" ? "-" + r.Chat.slice(5) : "-100" + r.Chat) === key
      );
    }
    return r.Chat.includes(key);
  };
  return rows.value.filter(
    (r) =>
      (category.value === "全部" ||
        (category.value === "频道") === (r.Kind === "channel")) &&
      (!key || r.Title.toLowerCase().includes(key) || byID(r)),
  );
});
async function scan() {
  if (loading.value || saving.value) return;
  loading.value = true;
  error.value = "";
  selected.value = [];
  rows.value = [];
  try {
    rows.value = await call<Conversation[]>("dialogs");
  } catch (e) {
    error.value = (e as Error).message || String(e);
  } finally {
    loading.value = false;
  }
}
async function add() {
  if (saving.value || !selected.value.length || user.value !== account) return;
  saving.value = true;
  error.value = "";
  try {
    const result = await call<{ IDs: string[] }>("linkDialogs", {
      IDs: selected.value,
    });
    emit("open", result.IDs.length === 1 ? result.IDs[0] : "");
  } catch (e) {
    error.value = (e as Error).message || String(e);
  } finally {
    saving.value = false;
  }
}
onMounted(scan);
onBeforeUnmount(() => {
  if (loading.value && user.value === account)
    call("stopDialogs").catch(() => {});
});
</script>
<template>
  <div class="library">
    <p>{{ t("选择已有群组或频道，加入后自动查找历史附件。文件按需下载。") }}</p>
    <div class="row tools">
      <div class="search">
        <Search /><input
          autofocus
          type="search"
          v-model="search"
          :placeholder="t('搜索名称或 ID')"
        />
      </div>
      <div class="toggle">
        <button
          v-for="tab in ['全部', '群组', '频道']"
          :key="tab"
          :class="{ active: category === tab }"
          :aria-pressed="category === tab"
          @click="category = tab"
        >
          {{ t(tab) }}
        </button>
      </div>
      <button
        class="square"
        :title="t('刷新')"
        :disabled="loading || saving"
        @click="scan"
      >
        <RefreshCw :class="{ spin: loading }" />
      </button>
    </div>
    <div class="choices">
      <div v-if="loading" class="placeholder">
        <LoaderCircle class="spin" />{{ t("扫描中") }}
      </div>
      <div v-else-if="!filtered.length" class="placeholder">
        {{ error || t("未找到群组或频道") }}
      </div>
      <div
        v-for="r in filtered"
        :key="r.Chat"
        class="choice"
        :class="{ picked: selected.includes(r.Chat) }"
      >
        <label class="row">
          <input
            type="checkbox"
            v-model="selected"
            :value="r.Chat"
            :disabled="!!r.Bound || r.Protected || saving"
            :aria-label="r.Title"
          />
          <FileArt :kind="r.Kind === 'channel' ? 'channel' : 'group'" compact />
          <span class="details">
            <b class="cut" :title="r.Title">{{ r.Title }}</b>
            <small class="cut"
              >{{
                t(
                  r.Kind === "channel"
                    ? "频道"
                    : r.Kind === "supergroup"
                      ? "超级群组"
                      : "群组",
                )
              }}
              · {{ r.Chat.replace(/^chat:/, "") }}</small
            >
          </span>
        </label>
        <span class="badge" :class="{ mint: r.CanUpload && !r.Protected }">{{
          t(r.Protected ? "内容受保护" : r.CanUpload ? "可上传" : "只读")
        }}</span>
        <button
          v-if="r.Bound"
          class="plain"
          :disabled="saving"
          @click="emit('open', r.Bound)"
        >
          {{ t("已加入") }}<ArrowRight />
        </button>
      </div>
    </div>
    <p v-if="error && rows.length" class="error">{{ error }}</p>
    <div class="row">
      <b>{{ t("已选") }} {{ selected.length }} / {{ rows.length }}</b>
      <span class="push" />
      <button :disabled="saving" @click="emit('close')">{{ t("取消") }}</button>
      <button
        class="primary"
        :disabled="!selected.length || saving"
        @click="add"
      >
        <LoaderCircle v-if="saving" class="spin" />{{ t("加入我的文件") }}
      </button>
    </div>
  </div>
</template>
<style scoped>
.library,
.choices,
.details {
  display: grid;
  min-width: 0;
}
.library {
  gap: 16px;
}
.library p {
  font-size: 14px;
}
.tools .search {
  min-width: 110px;
  max-width: none;
}
.tools .toggle button {
  width: auto;
  padding: 0 13px;
}
.choices {
  border: 2px solid var(--edge);
  border-radius: 8px;
  overflow: auto;
  height: clamp(165px, 39vh, 370px);
  align-content: start;
  background: var(--page);
}
.choice,
.placeholder {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 12px 16px;
}
.choice {
  background: var(--paper);
  border-bottom: 1px solid var(--line);
}
.choice.picked {
  background: var(--selected);
}
.choice label {
  min-width: 0;
  flex: 1;
}
.choice input {
  flex: none;
  margin: 0;
}
.file-symbol {
  width: 42px;
  flex: none;
}
.details {
  gap: 2px;
}
.placeholder {
  justify-content: center;
  min-height: 150px;
  overflow-wrap: anywhere;
}
.choice .badge:not(.mint) {
  background: var(--inset);
  color: var(--ink);
}
.choice button {
  font-size: 13px;
}
</style>
