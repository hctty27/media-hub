<script setup lang="ts">
import { computed, onMounted } from "vue";
import { RouterLink } from "vue-router";
import { getCategories, getResources } from "../api/public";
import { useRequest } from "../composables/useRequest";
import ResourceGrid from "../components/ResourceGrid.vue";
import SectionHeading from "../components/SectionHeading.vue";
import RequestState from "../components/RequestState.vue";
const {data,loading,error,reload} = useRequest(async signal => {
  const [resources,categories] = await Promise.all([getResources({ sort:"new",limit:24 },signal),getCategories(signal).catch(() => [])]);
  return { resources,categories };
});
const items = computed(() => data.value?.resources.items ?? []);
const featured = computed(() => items.value.filter(item => item.featured));
const hero = computed(() => featured.value[0] ?? items.value[0]);
const picks = computed(() => (featured.value.length ? featured.value : items.value).slice(0,4));
onMounted(reload);
</script>
<template>
  <main class="container">
    <RequestState :loading="loading" :error="error" @retry="reload">
      <section class="hero">
        <img v-if="hero?.cover_url" class="hero-image" :src="hero.cover_url" fetchpriority="high" decoding="async" alt="">
        <div class="hero-content"><div class="eyebrow">A WORLD OF VISUAL STORIES</div><h1>发现值得收藏的<br>每一个瞬间。</h1><p>精选视频、摄影作品与视觉合集。所有内容来自经过筛选的媒体档案，在这里发现更多值得观看和收藏的内容。</p><div class="button-row"><RouterLink class="btn btn-primary" to="/videos">探索视频 →</RouterLink><RouterLink class="btn" to="/photos">浏览图片</RouterLink></div></div>
      </section>
      <section class="stats">
        <div class="stat"><strong>{{ data?.resources.total ?? 0 }}</strong><span>公开资源</span></div><div class="stat"><strong>{{ items.filter(x=>x.video_count>0).length }}</strong><span>本页含视频资源</span></div><div class="stat"><strong>{{ items.filter(x=>x.image_count>0).length }}</strong><span>本页含图片资源</span></div><div class="stat"><strong>{{ items.reduce((n,x)=>n+x.asset_count,0) }}</strong><span>本页媒体文件</span></div>
      </section>
      <section v-if="data?.categories.length" class="section"><SectionHeading title="探索分类" subtitle="EXPLORE CATEGORIES"/><div class="category-row"><RouterLink v-for="category in data.categories.slice(0,8)" :key="category" class="chip" :to="{name:'photos',query:{category}}">{{ category }}</RouterLink></div></section>
      <section class="section"><SectionHeading title="编辑精选" subtitle="EDITOR'S PICKS" link="/videos"/><ResourceGrid :items="picks" empty="暂时还没有公开资源。管理员完成云盘同步并发布后，内容会显示在这里。"/></section>
      <section class="section"><SectionHeading title="最近更新" subtitle="LATEST UPDATES" link="/photos"/><ResourceGrid :items="items.slice(0,8)"/></section>
    </RequestState>
  </main>
</template>
