<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { RouterLink } from "vue-router";
import type { ResourceCard } from "../types/resource";
import { formatCount } from "../utils/format";
const props = withDefaults(defineProps<{ item: ResourceCard; eager?: boolean }>(),{eager:false});
const failed = ref(false);
watch(() => props.item.cover_url, () => { failed.value = false; });
const typeLabel = computed(() => props.item.video_count > 0 && props.item.image_count > 0 ? "MIXED" : props.item.video_count > 0 ? "VIDEO" : "PHOTO");
const countLabel = computed(() => props.item.video_count > 0 ? props.item.video_count + " 个视频" : props.item.image_count + " 张图片");
</script>
<template>
  <RouterLink class="public-card" :class="{ 'public-card--video':item.video_count>0, 'public-card--photo':item.video_count===0 }" :to="{name:'resource-detail',params:{slug:item.slug}}">
    <div class="public-card__poster">
      <img v-if="item.cover_url && !failed" :src="item.cover_url" :alt="item.title" :loading="eager?'eager':'lazy'" decoding="async" @error="failed=true">
      <div v-else class="public-card__placeholder"><span>MP</span></div>
      <div class="public-card__poster-shade"></div>
      <span class="public-card__type">{{ typeLabel }}</span>
      <span class="public-card__files">{{ countLabel }}</span>
    </div>
    <div class="public-card__body">
      <div class="public-card__title">{{ item.title }}</div>
      <div class="public-card__meta"><span class="public-card__category">{{ item.category_names?.join("、") || "未分类" }}</span><span>{{ formatCount(item.views) }} 浏览</span></div>
    </div>
  </RouterLink>
</template>
