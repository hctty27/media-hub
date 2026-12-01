<script setup lang="ts">
defineProps<{ loading: boolean; error: string }>();
defineEmits<{ retry: [] }>();
</script>
<template>
  <div v-if="loading" class="empty" role="status">正在载入资源…</div>
  <div v-else-if="error" class="empty" role="alert">{{ error }} <button class="btn" @click="$emit('retry')">重试</button></div>
  <slot v-else />
</template>
