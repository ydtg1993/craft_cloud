<script setup lang="ts">
import { ref, useId } from "vue";
import { Check, ChevronDown, Globe2 } from "@lucide/vue";
import { languages, t } from "./i18n";

const language = defineModel<string>({ required: true });
const codes = Object.keys(languages);
const listId = useId();
const trigger = ref<HTMLButtonElement>();
const open = ref(false);
const cursor = ref(0);

function show() {
  trigger.value?.focus();
  cursor.value = Math.max(0, codes.indexOf(language.value));
  open.value = true;
}
function choose(code: string) {
  language.value = code;
  open.value = false;
}
function move(step: number) {
  if (!open.value) return show();
  cursor.value = (cursor.value + step + codes.length) % codes.length;
}
</script>

<template>
  <div class="language-picker">
    <button
      ref="trigger"
      role="combobox"
      type="button"
      class="language-trigger"
      :aria-label="t('语言')"
      :aria-controls="listId"
      :aria-expanded="open"
      :aria-activedescendant="open ? listId + '-' + cursor : undefined"
      @click="open ? (open = false) : show()"
      @keydown.enter.prevent="open ? choose(codes[cursor]) : show()"
      @keydown.space.prevent="open ? choose(codes[cursor]) : show()"
      @keydown.down.prevent="move(1)"
      @keydown.up.prevent="move(-1)"
      @keydown.home.prevent="
        show();
        cursor = 0;
      "
      @keydown.end.prevent="
        show();
        cursor = codes.length - 1;
      "
      @keydown.esc.stop="open = false"
      @blur="open = false"
    >
      <Globe2 />
      <span class="cut">{{ languages[language] }}</span>
      <ChevronDown />
    </button>
    <div
      v-show="open"
      class="menu"
      :id="listId"
      role="listbox"
      :aria-label="t('语言')"
      @mousedown.prevent
    >
      <div
        v-for="(code, index) in codes"
        :key="code"
        :id="listId + '-' + index"
        role="option"
        :aria-selected="language === code"
        :class="{ current: cursor === index }"
        @pointermove="cursor = index"
        @click="choose(code)"
      >
        {{ languages[code] }}
        <Check v-if="language === code" :size="17" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.language-picker {
  position: relative;
  min-width: 0;
}
.language-trigger {
  width: 100%;
  justify-content: start;
}
.language-trigger svg:last-child {
  margin-left: auto;
  width: 16px;
}
.language-trigger[aria-expanded="true"] svg:last-child {
  transform: rotate(180deg);
}
.settings .language-trigger {
  background: var(--inset);
  color: var(--ink);
  font-weight: 500;
  box-shadow: none;
  transform: none;
  height: 41px;
}
.settings .language-trigger[aria-expanded="true"] {
  outline: 3px solid var(--focus);
  outline-offset: 2px;
}
.language-picker .menu {
  width: 100%;
  right: 0;
  min-width: 158px;
}
.settings .menu {
  left: 0;
}
[role="option"] {
  display: flex;
  align-items: center;
  justify-content: space-between;
  cursor: pointer;
  padding: 9px 12px;
  font-size: 14px;
  font-weight: 600;
  min-height: 39px;
  border-radius: 6px;
}
[aria-selected="true"] {
  background: var(--lilac);
}
.current {
  background: var(--yellow);
  color: var(--black);
}
</style>
