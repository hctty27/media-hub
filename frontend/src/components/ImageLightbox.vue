<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from "vue";
import type { MediaAsset } from "../types/resource";
const props = defineProps<{ asset: MediaAsset }>();
const emit = defineEmits<{ close: [] }>();
const closeButton = ref<HTMLButtonElement>();
const imageSrc = ref(props.asset.content_url);
const usingThumbnailFallback = ref(false);
let previous: HTMLElement | null = null;
let overflow = "";
function useThumbnailFallback() {
  const thumbnail = props.asset.thumbnail_url;
  if (usingThumbnailFallback.value || !thumbnail || thumbnail === imageSrc.value) return;
  usingThumbnailFallback.value = true;
  imageSrc.value = thumbnail;
}
watch(() => props.asset.id, () => {
  imageSrc.value = props.asset.content_url;
  usingThumbnailFallback.value = false;
});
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
      <div class="public-lightbox__content"><img :src="imageSrc" :alt="asset.name" @error="useThumbnailFallback"></div>
      <div class="public-lightbox__caption">{{ asset.name }}</div>
    </div>
  </Teleport>
</template>
