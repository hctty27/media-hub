<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { getResource } from "../api/public";
import { useRequest } from "../composables/useRequest";
import { assetKind, formatCount, formatSize } from "../utils/format";
import type { MediaAsset } from "../types/resource";
import ImageLightbox from "../components/ImageLightbox.vue";
import SectionHeading from "../components/SectionHeading.vue";
import RequestState from "../components/RequestState.vue";
const route = useRoute();
const router = useRouter();
function goBack(){
  if (typeof window.history.state?.back === "string") router.back();
  else void router.push("/");
}
const {data:item,loading,error,reload} = useRequest(signal => getResource(String(route.params.slug),signal));
const shown = ref(24);
const coverFailed = ref(false);
const failedThumbnails = ref(new Set<string>());
const selected = ref<MediaAsset|null>(null);
const videos = computed(() => item.value?.assets.filter(a => a.mime_type.startsWith("video/")) ?? []);
const images = computed(() => item.value?.assets.filter(a => a.mime_type.startsWith("image/")) ?? []);
watch(() => route.params.slug, () => { shown.value=24; selected.value=null; coverFailed.value=false; failedThumbnails.value = new Set(); void reload(); }, { immediate:true });
watch(item, value => {
  if (!value) return;
  document.title = value.title + " — FRAME";
  const description = value.description || "精选图片、视频与视觉合集。发现值得观看和收藏的内容。";
  document.querySelector('meta[name="description"]')?.setAttribute("content",description);
  document.querySelector('meta[property="og:title"]')?.setAttribute("content",document.title);
  document.querySelector('meta[property="og:description"]')?.setAttribute("content",description);
});
</script>
<template>
  <main class="container">
    <button class="detail-back" @click="goBack">← 返回资源列表</button>
    <RequestState :loading="loading" :error="error" @retry="reload">
      <div v-if="item" class="detail-layout">
        <div><div class="detail-cover"><img v-if="item.cover_url && !coverFailed" :src="item.cover_url" @error="coverFailed=true" fetchpriority="high" decoding="async" :alt="item.title"><div v-else class="cover-placeholder" style="height:250px">✳</div></div>
        <section class="section"><SectionHeading title="资源内容" :subtitle="item.assets.length+' FILES · '+videos.length+' VIDEOS · '+images.length+' IMAGES'"/>
          <div class="media-grid">
            <article v-for="asset in item.assets.slice(0,shown)" :key="asset.id" class="media-item">
              <video v-if="asset.mime_type.startsWith('video/')" controls preload="none" playsinline loading="lazy" :poster="asset.thumbnail_url"><source :src="asset.content_url" :type="asset.mime_type"></video>
              <button v-else-if="asset.mime_type.startsWith('image/')" class="media-image-button" :aria-label="'查看原图 '+asset.name" @click="selected=asset"><img v-if="asset.thumbnail_url && !failedThumbnails.has(asset.id)" :src="asset.thumbnail_url" :alt="asset.name" loading="lazy" decoding="async" @error="failedThumbnails.add(asset.id)"><div v-else class="cover-placeholder" style="aspect-ratio:16/10">✳</div></button>
              <div class="media-caption">{{ asset.name }} · {{ formatSize(asset.size_bytes) }}</div>
            </article>
            <div v-if="!item.assets.length" class="empty">该资源暂时没有可展示的媒体文件</div>
          </div>
          <button v-if="shown<item.assets.length" class="btn" @click="shown+=24">加载更多</button>
        </section></div>
        <aside class="detail-info"><div class="eyebrow">{{ item.category.toUpperCase() }} / COLLECTION</div><h1>{{ item.title }}</h1><p>{{ item.description || '暂无描述' }}</p><div class="detail-label">资源类型</div><div class="detail-value">{{ assetKind(item) }}</div><div class="detail-label">内容数量</div><div class="detail-value">{{ item.assets.length }} 个文件（{{ videos.length }} 个视频，{{ images.length }} 张图片）</div><div class="detail-label">浏览量</div><div class="detail-value">{{ formatCount(item.views) }}</div><div class="detail-label">分类</div><div class="tag-list"><span class="tag">{{ item.category }}</span></div></aside>
      </div>
    </RequestState>
    <ImageLightbox v-if="selected" :asset="selected" @close="selected=null"/>
  </main>
</template>
