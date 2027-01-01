<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import {
  CalendarDays,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronUp,
  Clock3,
} from "@lucide/vue";
import { fileTime, lang } from "./api";
import { t } from "./i18n";

const props = defineProps<{ start: string; end: string }>();
const emit = defineEmits<{ apply: [start: string, end: string] }>();
const fields = ["开始时间", "结束时间"];
const units = ["小时", "分钟", "秒"];
const defaults = ["00:00:00", "23:59:59"];
const draft = ref([props.start, props.end]);
const inputs = ref<HTMLInputElement[]>([]);
const active = ref(0);
const error = ref("");
const today = fileTime(Date.now() / 1000).slice(0, 10);
const month = ref((props.start || props.end || today).slice(0, 7));
const monthStart = computed(() => new Date(month.value + "-01T00:00:00Z"));
const monthTitle = computed(() =>
  monthStart.value.toLocaleDateString(lang.value, {
    timeZone: "UTC",
    year: "numeric",
    month: "long",
  }),
);
const weekdays = computed(() => {
  const fmt = new Intl.DateTimeFormat(lang.value, {
    weekday: lang.value === "zh" ? "narrow" : "short",
    timeZone: "UTC",
  });
  return Array.from({ length: 7 }, (_, i) =>
    fmt.format(Date.UTC(2024, 0, 1 + i)),
  );
});
const days = computed(() => {
  const d = new Date(monthStart.value);
  const offset = (d.getUTCDay() + 6) % 7;
  d.setUTCMonth(d.getUTCMonth() + 1, 0);
  return Array.from({ length: d.getUTCDate() }, (_, i) => ({
    label: i + 1,
    date: month.value + "-" + pad(i + 1),
    column: i === 0 ? offset + 1 : undefined,
  }));
});
function pad(n: number) {
  return String(n).padStart(2, "0");
}
function changeMonth(delta: number) {
  const d = new Date(monthStart.value);
  d.setUTCMonth(d.getUTCMonth() + delta);
  if (d.getUTCFullYear() >= 1 && d.getUTCFullYear() <= 9999)
    month.value = d.toISOString().slice(0, 7);
}
// Validate the numeric fields without applying the operating system's time zone.
function valid(value: string) {
  if (
    !/^[0-9]{4}-\d\d-\d\d \d\d:\d\d:\d\d$/.test(value) ||
    value.startsWith("0000")
  )
    return false;
  const iso = value.replace(" ", "T") + "Z";
  const d = new Date(iso);
  return (
    Number.isFinite(d.getTime()) &&
    d.toISOString().slice(0, 19) === iso.slice(0, 19)
  );
}
function fullValue(i: number) {
  const text = draft.value[i].trim();
  return /^\d{4}-\d{2}-\d{2}$/.test(text) ? text + " " + defaults[i] : text;
}
const dates = computed(() =>
  draft.value.map((_, i) =>
    valid(fullValue(i)) ? fullValue(i).slice(0, 10) : "",
  ),
);
const clock = computed(() =>
  (dates.value[active.value]
    ? fullValue(active.value).slice(11)
    : defaults[active.value]
  ).split(":"),
);

function activate(i: number) {
  active.value = i;
  const date = dates.value[i] || dates.value[1 - i];
  if (date) month.value = date.slice(0, 7);
}
function setValue(value: string) {
  draft.value[active.value] = value;
  error.value = "";
  activate(active.value);
}
function chooseDay(date: string) {
  setValue(date + " " + clock.value.join(":"));
}
function adjust(part: number, step: number) {
  const i = active.value;
  const parts = [...clock.value];
  const limit = part === 0 ? 24 : 60;
  parts[part] = pad((Number(parts[part]) + step + limit) % limit);
  setValue(
    (dates.value[i] || dates.value[1 - i] || today) + " " + parts.join(":"),
  );
}
async function editPart(part: number) {
  adjust(part, 0);
  await nextTick();
  const el = inputs.value[active.value];
  el.focus();
  el.setSelectionRange(11 + part * 3, 13 + part * 3);
}
function wholeDay() {
  draft.value = defaults.map((time) => today + " " + time);
  error.value = "";
  activate(0);
}
function submit() {
  const values = fields.map((_, i) => fullValue(i));
  const bad = values.findIndex((value) => value !== "" && !valid(value));
  if (bad !== -1) {
    error.value = t("请输入有效的日期和时间") + " (YYYY-MM-DD HH:mm:ss)";
    inputs.value[bad].focus();
  } else if (values[0] && values[1] && values[0] > values[1]) {
    error.value = t("开始时间不能晚于结束时间");
  } else {
    emit("apply", values[0], values[1]);
  }
}
</script>

<template>
  <form class="time-range" @submit.prevent="submit">
    <div class="range-inputs">
      <label
        v-for="(field, i) in fields"
        :key="field"
        class="field"
        :class="{ active: active === i }"
      >
        <span><CalendarDays :size="16" />{{ t(field) }}</span>
        <input
          ref="inputs"
          type="text"
          :autofocus="i === 0"
          v-model="draft[i]"
          :aria-label="t(field)"
          placeholder="YYYY-MM-DD HH:mm:ss"
          autocomplete="off"
          spellcheck="false"
          @focus="activate(i)"
          @click="activate(i)"
          @input="
            error = '';
            activate(i);
          "
          @blur="draft[i] = fullValue(i)"
        />
      </label>
    </div>
    <div class="picker">
      <div class="calendar">
        <div class="between">
          <button
            type="button"
            class="plain"
            :aria-label="t('上个月')"
            @click="changeMonth(-1)"
          >
            <ChevronLeft />
          </button>
          <b aria-live="polite">{{ monthTitle }}</b>
          <button
            type="button"
            class="plain"
            :aria-label="t('下个月')"
            @click="changeMonth(1)"
          >
            <ChevronRight />
          </button>
        </div>
        <div class="month-grid">
          <small v-for="day in weekdays" :key="day">{{ day }}</small>
          <button
            v-for="day in days"
            :key="day.date"
            type="button"
            class="plain day"
            :style="{ gridColumn: day.column }"
            :aria-label="day.date"
            :aria-pressed="dates.includes(day.date)"
            :aria-current="today === day.date ? 'date' : undefined"
            :class="{
              betweenDays:
                dates[0] && day.date > dates[0] && day.date < dates[1],
              first: day.date === dates[0],
              last: day.date === dates[1],
            }"
            @click="chooseDay(day.date)"
          >
            {{ day.label }}
          </button>
        </div>
      </div>
      <div class="clock">
        <b><Clock3 :size="17" />{{ t(fields[active]) }}</b>
        <div class="digits">
          <div v-for="(unit, i) in units" :key="unit">
            <button
              type="button"
              class="plain"
              :aria-label="'+1 ' + t(unit)"
              @click="adjust(i, 1)"
            >
              <ChevronUp />
            </button>
            <button
              type="button"
              class="plain digit"
              :aria-label="t(unit)"
              @click="editPart(i)"
            >
              {{ clock[i] }}
            </button>
            <button
              type="button"
              class="plain"
              :aria-label="'−1 ' + t(unit)"
              @click="adjust(i, -1)"
            >
              <ChevronDown />
            </button>
          </div>
        </div>
        <button
          type="button"
          class="now"
          @click="setValue(fileTime(Date.now() / 1000))"
        >
          {{ t("现在") }}
        </button>
      </div>
    </div>
    <p v-if="error" role="alert" class="error">{{ error }}</p>
    <div class="row">
      <button type="button" @click="wholeDay">{{ t("今天") }}</button>
      <small class="push">UTC+8</small>
      <button type="button" @click="emit('apply', '', '')">
        {{ t("清除") }}
      </button>
      <button class="primary">{{ t("确认") }}</button>
    </div>
  </form>
</template>

<style scoped>
:global(.modal.range-modal) {
  width: min(94vw, 600px);
}
.range-inputs,
.picker {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
}
.field span,
.clock b {
  display: flex;
  align-items: center;
  gap: 7px;
}
.field:first-child {
  --mark: var(--green);
}
.field:last-child {
  --mark: var(--blue);
}
.field span svg {
  color: var(--black);
  background: var(--mark);
  padding: 3px;
  width: 23px;
  height: 23px;
  border-radius: 6px;
  border: 1.5px solid var(--edge);
}
.field input[type="text"] {
  color: var(--ink);
  background: var(--inset);
  font-variant-numeric: tabular-nums;
  font-size: 16px;
  font-weight: 600;
  border-color: var(--edge);
  caret-color: var(--ink);
}
.field.active input[type="text"] {
  outline: 3px solid var(--mark);
  outline-offset: 0;
}
.field input::selection {
  color: var(--black);
  background: var(--mark);
}
.picker {
  grid-template-columns: 1fr 185px;
}
.calendar,
.clock {
  border: 2px solid var(--edge);
  border-radius: 11px;
  padding: 10px;
}
.calendar {
  background: var(--surface);
}
.calendar .between {
  margin-bottom: 5px;
}
.month-grid {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  grid-template-rows: 24px;
  grid-auto-rows: 1fr;
  height: 210px;
  text-align: center;
  align-items: center;
}
.month-grid small {
  font-weight: 600;
}
.day {
  height: 100%;
  font-variant-numeric: tabular-nums;
  border-radius: 7px;
}
.day[aria-current] {
  text-decoration: underline;
  text-underline-offset: 3px;
}
.day.betweenDays {
  background: var(--sky);
  color: var(--black);
  border-radius: 0;
}
:global(.dark .month-grid .day.betweenDays) {
  background: #a6badc;
}
.day.first,
.day.last {
  background: var(--green);
  color: var(--black);
  border: 2px solid var(--edge);
}
.day.last {
  background: var(--blue);
}
.day.first.last {
  background: linear-gradient(135deg, var(--green) 50%, var(--blue) 50%);
}
.time-range button.plain:hover {
  color: var(--black);
  background: var(--yellow);
}
.clock {
  background: var(--inset);
  display: flex;
  flex-direction: column;
  justify-content: space-evenly;
  align-items: center;
}
.digits {
  display: flex;
  gap: 12px;
}
.digits div {
  display: grid;
  gap: 4px;
  width: 42px;
  position: relative;
}
.digits div + div:before {
  content: ":";
  position: absolute;
  left: -8px;
  top: 50%;
  transform: translateY(-50%);
  font-weight: bold;
}
.digits .digit {
  font-size: 20px;
  font-variant-numeric: tabular-nums;
  border: 2px solid var(--edge);
  border-radius: 8px;
  background: var(--surface);
  min-height: 44px;
}
.now {
  min-height: 34px;
  padding: 5px 16px;
  background: var(--lilac);
}
@media (max-height: 720px) {
  :global(.range-modal .body) {
    padding: 16px 20px;
  }
  .month-grid {
    grid-template-rows: 21px;
    height: 177px;
  }
  form.time-range {
    gap: 12px;
  }
}
</style>
