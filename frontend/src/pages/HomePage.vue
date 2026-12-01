<script setup lang="ts">
import { computed, onMounted } from "vue";
import { RouterLink } from "vue-router";
import { getCategories, getResources } from "../api/public";
import { useRequest } from "../composables/useRequest";
import ResourceGrid from "../components/ResourceGrid.vue";
import SectionHeading from "../components/SectionHeading.vue";
import RequestState from "../components/RequestState.vue";
const {data,loading,error,reload}=useRequest(async signal=>{
  const [latest,popular,categories]=await Promise.all([
    getResources({sort:"new",limit:24},signal),
    getResources({sort:"popular",limit:8},signal),
    getCategories(signal).catch(()=>[]),
  ]);
  return {latest,popular,categories};
});
const items=computed(()=>data.value?.latest.items??[]);
const featured=computed(()=>items.value.filter(item=>item.featured));
const hero=computed(()=>featured.value[0]??items.value[0]);
const popular=computed(()=>data.value?.popular.items??[]);
function categoryCover(category:string){return items.value.find(item=>item.category===category&&item.cover_url)?.cover_url}
onMounted(reload);
</script>
<template>
  <main class="public-container public-home">
    <RequestState :loading="loading" :error="error" @retry="reload">
      <template v-if="data">
        <section class="public-hero" :class="{'public-hero--empty':!hero?.cover_url}">
          <img v-if="hero?.cover_url" class="public-hero__image" :src="hero.cover_url" :alt="hero.title" fetchpriority="high" decoding="async">
          <div class="public-hero__veil"></div>
          <div class="public-hero__content">
            <div class="public-hero__eyebrow"><span>FRAME / PRIVATE MEDIA ARCHIVE</span><i></i><span>{{featured.length?"EDITOR'S SELECTION":"LATEST COLLECTION"}}</span></div>
            <h1>值得观看的内容，<br><em>值得被好好收藏。</em></h1>
            <p>一个为影像与图片而设的私人媒体档案。探索精选合集、最新发布与值得再次打开的内容。</p>
            <div class="public-hero__actions"><RouterLink class="public-button public-button--accent" to="/videos">探索视频 <span>↗</span></RouterLink><RouterLink class="public-button public-button--glass" to="/photos">进入图片画廊</RouterLink></div>
            <div class="public-hero__foot"><span>CURATED MEDIA COLLECTION</span><span>18+ ACCESS · NO AUTOPLAY</span></div>
          </div>
          <div v-if="hero" class="public-hero__feature"><span>FEATURED COLLECTION</span><strong>{{hero.title}}</strong><small>{{hero.category}} · {{hero.asset_count}} 个文件</small></div>
          <div class="public-hero__index"><b>01</b><span>/</span><span>DISCOVER</span></div>
        </section>
        <section v-if="data.categories.length" class="public-category-section">
          <SectionHeading title="按分类探索" subtitle="BROWSE BY CATEGORY" link="/search"/>
          <div class="public-category-grid">
            <RouterLink v-for="(category,index) in data.categories.slice(0,8)" :key="category" class="public-category-tile" :to="{name:'search',query:{category}}">
              <img v-if="categoryCover(category)" :src="categoryCover(category)" alt="" loading="lazy" decoding="async">
              <div class="public-category-tile__shade"></div>
              <span class="public-category-tile__number">{{String(index+1).padStart(2,"0")}}</span>
              <strong>{{category}}</strong><span class="public-category-tile__arrow">↗</span>
            </RouterLink>
          </div>
        </section>
        <section v-if="featured.length" class="public-content-section">
          <SectionHeading title="编辑精选" subtitle="HANDPICKED FOR YOU" link="/videos"/>
          <ResourceGrid :items="featured.slice(0,8)" variant="wide" empty="管理员精选的内容将在这里展示。"/>
        </section>
        <section class="public-content-section">
          <SectionHeading title="最近更新" subtitle="FRESH FROM THE ARCHIVE" link="/videos"/>
          <ResourceGrid :items="items.slice(0,12)" empty="暂时没有公开内容。管理员发布资源后，会在这里展示。"/>
        </section>
        <section v-if="popular.length" class="public-content-section public-content-section--last">
          <SectionHeading title="大家正在看" subtitle="MOST VIEWED" link="/search"/>
          <ResourceGrid :items="popular.slice(0,8)" variant="compact"/>
        </section>
      </template>
    </RequestState>
  </main>
</template>
