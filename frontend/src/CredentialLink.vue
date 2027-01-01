<script setup lang="ts">
import { ref } from "vue";
import { ArrowUpRight, Copy, LoaderCircle } from "@lucide/vue";
import { call, native, tell } from "./api";
import { t } from "./i18n";

const url = "https://my.telegram.org/apps";
const state = ref<"idle" | "opening" | "sent" | "failed">("idle");
const address = ref<HTMLElement>();
// Keep native anchor navigation for a standalone web preview.
let preview = false;
native().catch(() => {
  preview = true;
});

async function open(event: MouseEvent) {
  if (preview) {
    state.value = "sent";
    return;
  }
  event.preventDefault();
  if (state.value === "opening") return;
  state.value = "opening";
  try {
    await call("link", { ID: "api" });
    state.value = "sent";
  } catch {
    state.value = "failed";
  }
}
async function copy() {
  try {
    if (preview) await navigator.clipboard.writeText(url);
    else await (await native()).Clipboard.SetText(url);
    tell(t("网址已复制"));
  } catch {
    if (address.value) window.getSelection()?.selectAllChildren(address.value);
    tell(t("请手动复制网址"));
  }
}
</script>

<template>
  <div class="credentials">
    <a
      class="hint"
      :href="url"
      target="_blank"
      rel="noopener noreferrer"
      :aria-busy="state === 'opening'"
      @click="open"
    >
      {{ t("获取 API 凭据") }}
      <LoaderCircle v-if="state === 'opening'" :size="16" class="spin" />
      <ArrowUpRight v-else :size="16" />
    </a>
    <div v-if="state !== 'idle'" class="link-fallback">
      <small role="status" :class="{ error: state === 'failed' }">{{
        t(
          state === "opening"
            ? "正在打开浏览器…"
            : state === "failed"
              ? "无法打开浏览器，请复制网址后手动访问。"
              : "请在浏览器中继续。未弹出时可复制网址。",
        )
      }}</small>
      <div class="between">
        <span ref="address">{{ url }}</span>
        <button
          class="plain"
          type="button"
          :title="t('复制网址')"
          @click="copy"
        >
          <Copy />{{ t("复制网址") }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.hint {
  color: inherit;
  font-size: 13px;
  font-weight: 700;
  text-underline-offset: 3px;
  display: flex;
  align-items: center;
  gap: 4px;
  width: max-content;
}
.hint:hover {
  color: var(--link);
}
.link-fallback {
  margin-top: 8px;
  padding: 10px 12px;
  background: var(--inset);
  border: 1px solid var(--line);
  border-radius: 9px;
}
.link-fallback .between {
  margin-top: 3px;
  gap: 6px;
  flex-wrap: wrap;
}
.link-fallback span {
  user-select: all;
  cursor: text;
  font-size: 13px;
  overflow-wrap: anywhere;
}
.link-fallback button {
  gap: 5px;
  color: var(--link);
  font-size: 13px;
}
.link-fallback button:hover {
  text-decoration: underline;
}
.link-fallback button svg {
  width: 15px;
  height: 15px;
}
</style>
