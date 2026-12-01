<script setup lang="ts">
import { RouterLink } from "vue-router";
defineProps<{ title: string; subtitle: string; link?: string }>();
</script>
<template>
  <div class="section-head"><div><div class="section-title">{{ title }}</div><div class="section-sub">{{ subtitle }}</div></div><RouterLink v-if="link" class="text-link" :to="link">查看全部 →</RouterLink></div>
</template>
