<script setup lang="ts">
import { computed, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { getCategories, getResources } from "../api/public";
import { useRequest } from "../composables/useRequest";
import type { ResourceSort } from "../types/resource";
import ResourceGrid from "../components/ResourceGrid.vue";
import Pagination from "../components/Pagination.vue";
import RequestState from "../components/RequestState.vue";
const route = useRoute();
const router = useRouter();
const search = computed(() => route.name === "search");
const videos = computed(() => route.name === "videos");
const q = computed(() => typeof route.query.q === "string" ? route.query.q : "");
const category = computed(() => typeof route.query.category === "string" ? route.query.category : "");
const sort = computed<ResourceSort>(() => {
  const value = route.query.sort;
  return value === "popular" || value === "oldest" || value === "title" ? value : "new";
});
const offset = computed(() => {
  const value = Number(route.query.offset ?? 0);
  return Number.isInteger(value) && value >= 0 && value <= 100000 ? value : 0;
});
const {data,loading,error,reload} = useRequest(async signal => {
  const [resources,categories] = await Promise.all([
    getResources({ q:q.value,category:category.value,sort:sort.value,offset:offset.value,kind:search.value?undefined:videos.value?"video":"image" },signal),
    getCategories(signal).catch(() => []),
  ]);
  return { resources,categories };
});
watch(() => route.fullPath, reload, { immediate: true });
function change(values: {category?:string;sort?:string;offset?:number}) {
  const next = {...route.query,...values};
  if (values.offset === undefined) delete next.offset;
  void router.push({path:route.path,query:next});
}
</script>
<template>
  <main class="container">
    <div class="page-heading"><div class="eyebrow">{{ search?'SEARCH RESULTS':videos?'WATCH & DISCOVER':'VISUAL GALLERY' }}</div><h1>{{ search?'搜索结果':videos?'视频资源':'图片资源' }}</h1><p>{{ search?'“'+q+'”':videos?'从短片到长视频，发现值得观看的内容。':'用视觉探索世界，浏览摄影与图片合集。' }}</p></div>
    <RequestState :loading="loading" :error="error" @retry="reload">
      <template v-if="data">
        <div v-if="!search" class="toolbar"><div class="category-row" style="margin:0"><button class="chip" :class="{active:!category}" @click="change({category:''})">全部</button><button v-for="c in data.categories" :key="c" class="chip" :class="{active:category===c}" @click="change({category:c})">{{ c }}</button></div><select class="select" :value="sort" aria-label="排序" @change="change({sort:($event.target as HTMLSelectElement).value})"><option value="new">最新发布</option><option value="popular">最多浏览</option><option value="oldest">最早发布</option><option value="title">标题排序</option></select></div>
        <div class="section-head"><span class="result-count">{{ data.resources.total }} 条资源</span></div>
        <ResourceGrid :items="data.resources.items" empty="没有找到匹配的资源"/>
        <Pagination :total="data.resources.total" :limit="data.resources.limit" :offset="data.resources.offset" @change="offset => change({offset})"/>
      </template>
    </RequestState>
  </main>
</template>
