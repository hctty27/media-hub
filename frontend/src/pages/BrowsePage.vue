<script setup lang="ts">
import { computed, watch } from "vue";
import { useRoute,useRouter } from "vue-router";
import { getCategories,getResources } from "../api/public";
import { useRequest } from "../composables/useRequest";
import type { ResourceSort } from "../types/resource";
import ResourceGrid from "../components/ResourceGrid.vue";
import Pagination from "../components/Pagination.vue";
import RequestState from "../components/RequestState.vue";
const route=useRoute();
const router=useRouter();
const q=computed(()=>typeof route.query.q==="string"?route.query.q:"");
const category=computed(()=>typeof route.query.category==="string"?route.query.category:"");
const sort=computed<ResourceSort>(()=>{const value=route.query.sort;return value==="popular"||value==="oldest"||value==="title"?value:"new"});
const offset=computed(()=>{const value=Number(route.query.offset??0);return Number.isInteger(value)&&value>=0&&value<=100000?value:0});
const heading=computed(()=>q.value?"搜索结果":"全部资源");
const {data,loading,error,reload}=useRequest(async signal=>{
  const [resources,categories]=await Promise.all([
    getResources({q:q.value,category:category.value,sort:sort.value,offset:offset.value},signal),
    getCategories(signal).catch(()=>[]),
  ]);
  return {resources,categories};
});
watch(()=>route.fullPath,reload,{immediate:true});
function change(values:{category?:string;sort?:string;offset?:number}){
  const next={...route.query,...values};
  if(values.offset===undefined) delete next.offset;
  if(values.category==="") delete next.category;
  if(values.sort==="new") delete next.sort;
  void router.push({path:route.path,query:next});
}
function clearFilters(){void router.push({path:route.path,query:q.value?{q:q.value}:{}})}
</script>
<template>
  <main class="public-container public-browse">
    <header class="public-page-heading">
      <div><p class="public-eyebrow">MEDIA ARCHIVE</p><h1>{{heading}}</h1><p class="public-page-heading__description">{{q?'搜索关键词：'+q:'按分类浏览资源，或输入关键词搜索。'}}</p></div>
      <div class="public-page-heading__aside"><span>FRAME ARCHIVE</span><strong>18<span>+</span></strong></div>
    </header>
    <RequestState :loading="loading" :error="error" @retry="reload">
      <template v-if="data">
        <section class="public-filter-panel">
          <div class="public-filter-panel__top"><div><span class="public-filter-panel__label">FILTER BY CATEGORY</span><strong>{{category||"全部分类"}}</strong></div><label class="public-sort">排序方式<select :value="sort" @change="change({sort:($event.target as HTMLSelectElement).value})"><option value="new">最新发布</option><option value="popular">最多浏览</option><option value="oldest">最早发布</option><option value="title">标题排序</option></select></label></div>
          <div class="public-filter-chips"><button class="public-filter-chip" :class="{active:!category}" @click="change({category:''})">全部</button><button v-for="c in data.categories" :key="c" class="public-filter-chip" :class="{active:category===c}" @click="change({category:c})">{{c}}</button></div>
        </section>
        <div class="public-results-bar"><div><strong>{{data.resources.total.toLocaleString("zh-CN")}}</strong><span>条内容</span><span v-if="q" class="public-results-query">“{{q}}”</span></div><button v-if="category||sort!=='new'" class="public-clear-filter" @click="clearFilters">清除筛选 ×</button></div>
        <ResourceGrid :items="data.resources.items" empty="没有找到匹配的内容，试试其他关键词或分类。"/>
        <Pagination :total="data.resources.total" :limit="data.resources.limit" :offset="data.resources.offset" @change="next=>change({offset:next})"/>
      </template>
    </RequestState>
  </main>
</template>
