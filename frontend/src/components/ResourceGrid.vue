<script setup lang="ts">
import ResourceCardView from "./ResourceCard.vue";
import type { ResourceCard } from "../types/resource";
withDefaults(defineProps<{ items: ResourceCard[]; empty?: string; variant?: "standard" | "compact" | "wide"; eagerCount?: number }>(), {
  empty: "暂时没有匹配的内容",
  variant: "standard",
  eagerCount: 0,
});
</script>
<template>
  <div v-if="items.length" class="public-grid" :class="'public-grid--'+variant">
    <ResourceCardView v-for="(item,index) in items" :key="item.id" :item="item" :eager="index<eagerCount" />
  </div>
  <div v-else class="public-empty"><span class="public-empty__mark" aria-hidden="true">MP</span><strong>这里暂时还没有内容</strong><p>{{ empty }}</p></div>
</template>
