<script setup lang="ts">
import { RouterLink } from "vue-router";
defineProps<{ title: string; subtitle?: string; link?: string; linkLabel?: string }>();
</script>
<template>
  <header class="public-section-heading">
    <div><p v-if="subtitle" class="public-section-heading__eyebrow">{{ subtitle }}</p><h2>{{ title }}</h2></div>
    <RouterLink v-if="link" class="public-section-heading__link" :to="link">{{ linkLabel || "查看全部" }} <span aria-hidden="true">↗</span></RouterLink>
  </header>
</template>
