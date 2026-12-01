<script setup lang="ts">
import { ref, watch } from "vue";
import { RouterLink } from "vue-router";
import type { ResourceCard } from "../types/resource";
import { assetKind, formatCount } from "../utils/format";
const props = defineProps<{ item: ResourceCard }>();
const failed = ref(false);
watch(() => props.item.cover_url, () => { failed.value = false; });
</script>
<template>
  <RouterLink class="resource-card" :to="{name:'resource-detail',params:{slug:item.slug}}">
    <div class="cover"><img v-if="item.cover_url && !failed" :src="item.cover_url" :alt="item.title" loading="lazy" decoding="async" @error="failed = true"><div v-else class="cover-placeholder">✳</div><span class="kind-tag">{{ assetKind(item) }}</span><span class="cover-count">{{ item.asset_count }} 个文件</span></div>
    <div class="card-body"><div class="card-title">{{ item.title }}</div><div class="card-description">{{ item.description || '暂无描述' }}</div><div class="card-meta"><span>{{ item.category }}</span><span>{{ formatCount(item.views) }} 浏览</span></div></div>
  </RouterLink>
</template>
