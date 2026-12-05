<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { RouterLink } from "vue-router";
import { getCategoryTree, getResources } from "../api/public";
import { useRequest } from "../composables/useRequest";
import ResourceGrid from "../components/ResourceGrid.vue";
import SectionHeading from "../components/SectionHeading.vue";
import RequestState from "../components/RequestState.vue";

const {data:latest,loading,error,reload}=useRequest(signal=>getResources({sort:"new",limit:24},signal));
const {data:categories,loading:categoryLoading,error:categoryError,reload:reloadCategories}=useRequest(getCategoryTree);
const {data:popularPage,loading:popularLoading,error:popularError,reload:reloadPopular}=useRequest(signal=>getResources({sort:"popular",limit:8},signal));
// Featured items come from their own query so older featured resources are not lost behind the latest 24.
const {data:featuredPage,loading:featuredLoading,reload:reloadFeatured}=useRequest(signal=>getResources({featured:true,sort:"new",limit:8},signal));
const items=computed(()=>latest.value?.items??[]);
const featured=computed(()=>featuredPage.value?.items??[]);
// Hero background is a featured item's cover; without one the hero falls back to the brand gradient.
const hero=computed(()=>featured.value.find(item=>item.cover_url));
const heroFailed=ref(false);
watch(()=>hero.value?.cover_url,()=>{heroFailed.value=false});
const popular=computed(()=>popularPage.value?.items??[]);
const failedCategories=ref(new Set<number>());
const roots=computed(()=>categories.value?.filter(c=>c.level===1)??[]);
function categoryCover(id:number){const children=new Set(categories.value?.filter(c=>c.parent_id===id).map(c=>c.id));return items.value.find(item=>item.category_ids?.some(cid=>children.has(cid))&&item.cover_url)?.cover_url}
watch(items,()=>{failedCategories.value=new Set()});
function loadHome(){
  void reload();
  void reloadCategories();
  void reloadPopular();
  void reloadFeatured();
}
loadHome();
</script>
<template>
  <main class="public-container public-home">
    <div v-if="loading||featuredLoading" class="public-hero-placeholder" role="status" aria-label="正在载入首页"></div>
    <RequestState v-else :loading="false" :error="error" @retry="reload">
      <section v-if="latest" class="public-hero" :class="{'public-hero--empty':!hero?.cover_url||heroFailed}">
        <img v-if="hero?.cover_url&&!heroFailed" class="public-hero__image" :src="hero.cover_url" alt="" fetchpriority="high" decoding="async" @error="heroFailed=true">
        <div class="public-hero__veil"></div>
        <div class="public-hero__content">
          <span class="public-hero__eyebrow">MP · 成人媒体 · 18+</span>
          <h1>探索私密影像，<br><em>发现更多精彩。</em></h1>
          <p>专为成年用户打造的图片与视频内容空间，尊重隐私、授权与内容安全。</p>
          <div class="public-hero__actions"><RouterLink class="public-button public-button--accent" to="/search">探索全部内容 <span aria-hidden="true">↗</span></RouterLink></div>
        </div>
      </section>
    </RequestState>
    <section v-if="roots.length" class="public-category-section">
      <SectionHeading title="按分类探索" link="/search"/>
      <div class="public-category-grid">
        <RouterLink v-for="category in roots.slice(0,8)" :key="category.id" class="public-category-tile" :to="{name:'search',query:{category_id:String(category.id)}}">
          <img v-if="categoryCover(category.id)&&!failedCategories.has(category.id)" :src="categoryCover(category.id)" alt="" loading="lazy" decoding="async" @error="failedCategories.add(category.id)">
          <div class="public-category-tile__shade"></div>
          <strong>{{category.name}}</strong><span class="public-category-tile__arrow" aria-hidden="true">↗</span>
        </RouterLink>
      </div>
    </section>
    <p v-else-if="categoryError" class="public-optional-error">分类暂时无法加载。 <button type="button" @click="reloadCategories">重试</button></p>
    <div v-else-if="categoryLoading" class="public-category-placeholder" aria-hidden="true"><span v-for="n in 4" :key="n"></span></div>
    <section v-if="featured.length" class="public-content-section">
      <SectionHeading title="编辑精选" />
      <ResourceGrid :items="featured.slice(0,8)" variant="wide" empty="暂时没有精选资源。"/>
    </section>
    <section v-if="latest" class="public-content-section">
      <SectionHeading title="最近更新" link="/search"/>
      <ResourceGrid :items="items.slice(0,12)" empty="暂时没有公开内容。"/>
    </section>
    <section v-else-if="loading" class="public-content-section" aria-label="资源加载中"><SectionHeading title="最近更新"/><RequestState :loading="true" error="" skeleton/></section>
    <section v-if="popular.length" class="public-content-section public-content-section--last">
      <SectionHeading title="热门资源" link="/search?sort=popular"/>
      <ResourceGrid :items="popular.slice(0,8)" variant="compact"/>
    </section>
    <p v-else-if="popularError" class="public-optional-error">热门资源暂时无法加载。 <button type="button" @click="reloadPopular">重试</button></p>
    <section v-else-if="popularLoading" class="public-content-section" aria-label="热门资源加载中"><SectionHeading title="热门资源"/><RequestState :loading="true" error="" skeleton/></section>
  </main>
</template>
