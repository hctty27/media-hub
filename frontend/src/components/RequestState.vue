<script setup lang="ts">
defineProps<{ loading: boolean; error: string; skeleton?: boolean }>();
defineEmits<{ retry: [] }>();
</script>
<template>
  <div v-if="loading && skeleton" class="public-grid public-loading-grid" role="status" aria-label="正在载入内容"><div v-for="n in 6" :key="n" class="public-loading-card" aria-hidden="true"><i/><b/><small/></div></div>
  <div v-else-if="loading" class="public-loading" role="status"><span class="public-loader"></span><span>正在载入内容…</span></div>
  <div v-else-if="error" class="public-error" role="alert"><strong>内容暂时无法载入</strong><p>{{ error }}</p><button class="public-button public-button--outline" @click="$emit('retry')">重新加载</button></div>
  <slot v-else />
</template>
