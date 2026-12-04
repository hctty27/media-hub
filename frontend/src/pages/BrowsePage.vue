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
const {data,loading,error,reload}=useRequest(signal=>getResources({q:q.value,category:category.value,sort:sort.value,offset:offset.value},signal),{keepPrevious:true});
const {data:categories,error:categoryError,reload:reloadCategories}=useRequest(getCategories);
void reloadCategories();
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
      <h1>{{heading}}</h1>
    </header>
    <section class="public-filter-panel">
          <div class="public-filter-panel__top"><strong>{{category||"全部分类"}}</strong><label class="public-sort">排序方式<select :value="sort" @change="change({sort:($event.target as HTMLSelectElement).value})"><option value="new">最新发布</option><option value="popular">最多浏览</option><option value="oldest">最早发布</option><option value="title">标题排序</option></select></label></div>
          <div class="public-filter-chips"><button class="public-filter-chip" :class="{active:!category}" @click="change({category:''})">全部</button><button v-for="c in categories??[]" :key="c" class="public-filter-chip" :class="{active:category===c}" @click="change({category:c})">{{c}}</button></div>
        <p v-if="categoryError" class="public-optional-error">分类加载失败。 <button type="button" @click="reloadCategories">重试</button></p>
    </section>
    <RequestState :loading="loading&&!data" :error="error" @retry="reload" skeleton>
      <template v-if="data">
        <div class="public-refreshable" :class="{'is-refreshing':loading}" :aria-busy="loading">
        <div class="public-results-bar"><div><strong>{{data.total.toLocaleString("zh-CN")}}</strong><span>条内容</span><span v-if="q" class="public-results-query">“{{q}}”</span></div><button v-if="category||sort!=='new'" class="public-clear-filter" @click="clearFilters">清除筛选 ×</button></div>
        <ResourceGrid :items="data.items" :eager-count="4" empty="没有找到匹配的内容，试试其他关键词或分类。"/>
        <Pagination :total="data.total" :limit="data.limit" :offset="data.offset" @change="next=>change({offset:next})"/>
        </div>
      </template>
    </RequestState>
  </main>
</template>
