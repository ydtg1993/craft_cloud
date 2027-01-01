<script setup lang="ts">
import { ref, onMounted, onUnmounted } from "vue";
import { X } from "@lucide/vue";
defineProps<{ title: string; wide?: boolean }>();
const emit = defineEmits<{ close: [] }>();
const el = ref<HTMLDialogElement>();
onMounted(() => {
  el.value?.showModal();
  el.value?.querySelector<HTMLInputElement>("[autofocus]")?.focus();
});
onUnmounted(() => el.value?.close());
</script>
<template>
  <dialog
    ref="el"
    class="modal"
    :class="{ wide }"
    @cancel.prevent="emit('close')"
    @click.self="emit('close')"
  >
    <div class="sheet">
      <header class="between">
        <h3>{{ title }}</h3>
        <button class="plain" aria-label="Close" @click="emit('close')">
          <X />
        </button>
      </header>
      <div class="body"><slot /></div>
    </div>
  </dialog>
</template>
