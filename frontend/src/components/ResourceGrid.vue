<script setup lang="ts">
import ResourceCardView from "./ResourceCard.vue";
import type { ResourceCard } from "../types/resource";
withDefaults(defineProps<{ items: ResourceCard[]; empty?: string }>(), { empty: "暂无公开资源" });
</script>
<template>
  <div class="resource-grid">
    <ResourceCardView v-for="item in items" :key="item.id" :item="item" />
    <div v-if="!items.length" class="empty">{{ empty }}</div>
  </div>
</template>
