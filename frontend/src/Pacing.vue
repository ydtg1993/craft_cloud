<script setup lang="ts">
import { computed, ref } from "vue";
import { Timer, ShieldAlert } from "@lucide/vue";
import { type Summary, call, tell, user } from "./api";
import { t } from "./i18n";
import Modal from "./Modal.vue";
const props = defineProps<{ summary: Summary }>();
const emit = defineEmits<{ refresh: [] }>();
const state = computed(() => props.summary.Pacing);
const checking = ref(false);
const reasons: Record<string, string> = {
  batch: "批量发送间隔",
  delete: "删除间隔",
  busy: "队列繁忙",
  backoff: "失败后等待",
  recovery: "逐步恢复",
  window: "等待额度恢复",
};
function duration(seconds: number) {
  return (
    Math.floor(seconds / 60) +
    "m " +
    String(seconds % 60).padStart(2, "0") +
    "s"
  );
}
async function resume() {
  try {
    await call("resumeAccount", { Confirm: true });
    checking.value = false;
    emit("refresh");
  } catch (e) {
    checking.value = false;
    tell(e);
  }
}
</script>
<template>
  <div
    v-if="user !== 'local'"
    class="pace-panel"
    :class="{ warning: state.Held || state.ServerWait }"
  >
    <div class="row">
      <ShieldAlert v-if="state.Held || state.ServerWait" /><Timer v-else />
      <b v-if="state.Held">{{ t("发送已暂停") }}</b>
      <b v-else-if="state.ServerWait"
        >{{ t("Telegram 要求等待") }} · {{ duration(state.ServerWait) }}</b
      >
      <b v-else-if="state.Sending">{{ t("正在发送") }}</b>
      <b v-else-if="state.Wait"
        >{{ t(reasons[state.Reason] || "最早可发送") }} ·
        {{ duration(state.Wait) }}</b
      >
      <b v-else>{{ t("发送策略") }}</b>
    </div>
    <button v-if="state.Held" @click="checking = true">
      {{ t("核对账号") }}
    </button>
    <span v-else class="pace-budget">
      <b>{{ t("剩余额度") }}</b>
      <span
        >{{ t("上传") }} {{ state.Remaining }} /
        {{ summary.Settings.WindowLimit }}</span
      >
      <span
        >{{ t("删除批次") }} {{ state.DeleteRemaining }} /
        {{ state.DeleteLimit }}
        <template
          v-if="
            !state.ServerWait &&
            state.DeleteWait &&
            state.DeleteWait !== state.Wait
          "
        >
          · {{ duration(state.DeleteWait) }}</template
        >
      </span>
      <span>5 min</span>
    </span>
    <Modal v-if="checking" :title="t('核对账号')" @close="checking = false">
      <p>{{ t("请在 Telegram 确认账号限制已解除，再恢复队列。") }}</p>
      <button class="primary" @click="resume">{{ t("恢复队列") }}</button>
    </Modal>
  </div>
</template>
