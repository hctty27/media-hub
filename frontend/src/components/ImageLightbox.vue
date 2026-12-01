<script setup lang="ts">
import { onMounted, onUnmounted, ref } from "vue";
import type { MediaAsset } from "../types/resource";
defineProps<{ asset: MediaAsset }>();
const emit = defineEmits<{ close: [] }>();
const closeButton = ref<HTMLButtonElement>();
let previous: HTMLElement | null = null;
let overflow = "";
function onKey(event: KeyboardEvent) {
  if (event.key === "Escape") emit("close");
  if (event.key === "Tab") { event.preventDefault(); closeButton.value?.focus(); }
}
onMounted(() => {
  previous = document.activeElement as HTMLElement | null;
  overflow = document.body.style.overflow;
  document.body.style.overflow = "hidden";
  document.addEventListener("keydown", onKey);
  closeButton.value?.focus();
});
onUnmounted(() => {
  document.removeEventListener("keydown", onKey);
  document.body.style.overflow = overflow;
  previous?.focus();
});
</script>
<template>
  <Teleport to="body">
    <div class="public-lightbox" role="dialog" aria-modal="true" aria-label="图片预览" @click.self="emit('close')">
      <button ref="closeButton" class="public-lightbox__close" aria-label="关闭预览" @click="emit('close')">×</button>
      <div class="public-lightbox__content"><img :src="asset.content_url" :alt="asset.name"></div>
      <div class="public-lightbox__caption">{{ asset.name }}</div>
    </div>
  </Teleport>
</template>
