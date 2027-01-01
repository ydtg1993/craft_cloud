<script setup lang="ts">
import { ref } from "vue";
import { ChevronLeft, ChevronRight, Pause, RotateCw, X } from "@lucide/vue";
import { t } from "./i18n";
import { call, tell, type Summary, type Job, size, stamp } from "./api";
import Modal from "./Modal.vue";
import CraftIcon from "./CraftIcon.vue";
import CloudBadge from "./CloudBadge.vue";
import Pacing from "./Pacing.vue";
defineProps<{ summary: Summary }>();
const offset = defineModel<number>("offset", { required: true }),
  emit = defineEmits<{ refresh: [] }>();
const risky = ref<Job>();
function removalSelection(j: Job) {
  return (
    !!j.Bundle &&
    !j.Watch &&
    !j.Archived &&
    ["delete", "rmdir", "leave"].includes(j.Kind) &&
    ["queued", "waiting", "paused"].includes(j.Status)
  );
}
async function act(j: Job, mode: string, confirmed = false) {
  if (mode === "retry" && j.Status === "review" && !confirmed) {
    risky.value = j;
    return;
  }
  try {
    await call("job", { ID: j.ID, Mode: mode, Confirm: confirmed });
    risky.value = undefined;
    emit("refresh");
  } catch (e) {
    tell(e);
  }
}
</script>
<template>
  <section class="scroller">
    <div class="between title">
      <h3>{{ t("任务记录") }} · {{ summary.JobCount }}</h3>
      <div class="badge mint">{{ t("进行中") }} {{ summary.Active }}</div>
    </div>
    <Pacing :summary="summary" @refresh="emit('refresh')" />
    <div class="empty" v-if="!summary.JobCount">
      <CloudBadge />
      <h3>{{ t("暂无传输任务") }}</h3>
    </div>
    <div v-for="j in summary.Jobs" :key="j.ID" class="job box">
      <div class="between">
        <b class="cut"><CraftIcon name="transfer" />{{ j.Item.Name }}</b
        ><span class="badge" :class="j.Status">{{
          t(j.Auto && j.Status === "queued" ? "已暂停" : j.Status)
        }}</span>
      </div>
      <div class="bar"><i :style="{ width: j.Progress + '%' }"></i></div>
      <div class="between">
        <small
          >{{ t(j.Kind) }}
          <template v-if="j.GroupCount > 1">
            ·
            {{
              t(
                ["delete", "cleanup"].includes(j.Kind)
                  ? "批量删除"
                  : "分组发送",
              )
            }}
            × {{ j.GroupCount }}</template
          >
          · {{ j.Archived ? j.LegacySize || "V1" : size(j.Item.Size) }} ·
          {{ stamp(j.Time / 1000) }} · {{ j.Progress }}%</small
        >
        <div class="row removal-actions" v-if="removalSelection(j)">
          <button
            v-if="j.Status === 'paused'"
            class="plain"
            @click="act(j, 'resumeSelection')"
          >
            <RotateCw />{{ t("继续本批") }}
          </button>
          <button v-else class="plain" @click="act(j, 'pauseSelection')">
            <Pause />{{ t("暂停本批") }}
          </button>
          <button class="plain" @click="act(j, 'cancelSelection')">
            <X />{{ t("取消剩余任务") }}
          </button>
        </div>
        <div class="row" v-else>
          <button
            v-if="
              (['queued', 'waiting', 'running'].includes(j.Status) &&
                ['upload', 'download'].includes(j.Kind)) ||
              (['queued', 'waiting'].includes(j.Status) &&
                ['delete', 'leave', 'rmdir', 'cleanup'].includes(j.Kind))
            "
            class="plain"
            @click="act(j, 'pause')"
            :title="t('暂停')"
          >
            <Pause />
          </button>
          <button
            v-if="
              j.Status === 'paused' ||
              (j.Status === 'review' &&
                !['delete', 'rmdir', 'leave'].includes(j.Kind)) ||
              (['failed', 'cancelled'].includes(j.Status) &&
                (!j.Watch || j.Kind === 'cleanup') &&
                !j.Archived &&
                !['delete', 'rmdir', 'leave'].includes(j.Kind))
            "
            class="plain"
            @click="act(j, 'retry')"
          >
            <RotateCw />{{ t("重试") }}
          </button>
          <button
            v-if="
              (j.Status === 'running' &&
                ['download', 'upload'].includes(j.Kind)) ||
              ['waiting', 'queued', 'review', 'paused'].includes(j.Status)
            "
            class="plain"
            @click="act(j, 'cancel')"
          >
            <X />{{ t("取消") }}
          </button>
        </div>
      </div>
      <small class="error" v-if="j.Error"
        >{{ j.Error }} {{ j.Status === "waiting" ? stamp(j.After) : "" }}</small
      >
    </div>
    <div class="pager" v-if="summary.JobCount > 100">
      <button :disabled="!offset" @click="offset -= 100"><ChevronLeft /></button
      >{{ offset / 100 + 1
      }}<button
        :disabled="offset + 100 >= summary.JobCount"
        @click="offset += 100"
      >
        <ChevronRight />
      </button>
    </div>
    <Modal v-if="risky" :title="t('重试')" @close="risky = undefined"
      ><p>{{ t("请先确认远端未完成此操作，避免重复发送。") }}</p>
      <button class="primary" @click="act(risky, 'retry', true)">
        {{ t("确认") }}
      </button></Modal
    >
  </section>
</template>
