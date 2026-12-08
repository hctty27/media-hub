<script setup lang="ts">
import { computed,onMounted,onScopeDispose,ref,watch } from "vue";
import { RouterLink,useRoute,useRouter } from "vue-router";
import { getResource,getResources } from "../api/public";
import { useRequest } from "../composables/useRequest";
import { formatCount,formatSize } from "../utils/format";
import type { MediaAsset,ResourceCard } from "../types/resource";
import ImageLightbox from "../components/ImageLightbox.vue";
import ResourceGrid from "../components/ResourceGrid.vue";
const route=useRoute();
const router=useRouter();
function goBack(){if(typeof window.history.state?.back==="string") router.back();else void router.push("/")}
const {data:item,loading,error,reload}=useRequest(signal=>getResource(String(route.params.slug),signal));
const shown=ref(24);
const failedThumbnails=ref(new Set<string>());
const selected=ref<MediaAsset|null>(null);
const related=ref<ResourceCard[]>([]);
let relatedController:AbortController|undefined;
const videos=computed(()=>item.value?.assets.filter(a=>a.mime_type.startsWith("video/"))??[]);
const images=computed(()=>item.value?.assets.filter(a=>a.mime_type.startsWith("image/"))??[]);
const visibleVideos=computed(()=>videos.value.slice(0,shown.value));
const visibleImages=computed(()=>images.value.slice(0,shown.value));
function columnsForWidth(width:number){return width<=760?2:width<=1080?3:width<=1439?4:5}
const photoColumnCount=ref(typeof window==="undefined"?2:columnsForWidth(window.innerWidth));
function updatePhotoColumns(){photoColumnCount.value=columnsForWidth(window.innerWidth)}
onMounted(()=>window.addEventListener("resize",updatePhotoColumns,{passive:true}));
onScopeDispose(()=>window.removeEventListener("resize",updatePhotoColumns));
const photoColumns=computed(()=>{
  const columns=Array.from({length:photoColumnCount.value},()=>({assets:[] as MediaAsset[],height:0}));
  for(const asset of visibleImages.value){
    let target=0;
    for(let index=1;index<columns.length;index++)if(columns[index].height<columns[target].height)target=index;
    const ratio=asset.width>0&&asset.height>0?asset.height/asset.width:0.75;
    columns[target].assets.push(asset);
    columns[target].height+=ratio*1000+38+12;
  }
  return columns.map(column=>column.assets);
});
const visibleCategories=computed(()=>(item.value?.category_ids??[]).map((id,i)=>({id,name:item.value?.category_names?.[i]??String(id)})));
const firstCategory=computed(()=>visibleCategories.value[0]);
function durationLabel(ms:number){
  if(!ms)return "";
  const seconds=Math.floor(ms/1000),hours=Math.floor(seconds/3600),minutes=Math.floor((seconds%3600)/60),rest=seconds%60;
  return hours?hours+":"+String(minutes).padStart(2,"0")+":"+String(rest).padStart(2,"0"):minutes+":"+String(rest).padStart(2,"0");
}
watch(()=>route.params.slug,()=>{shown.value=24;selected.value=null;failedThumbnails.value=new Set();related.value=[];void reload()},{immediate:true});
watch(item,async value=>{
  relatedController?.abort();related.value=[];
  if(!value)return;
  document.title=value.title+" — MP 18+";
  const description=value.description||"精选成人媒体合集。仅供达到所在地区法定成年年龄的用户访问。";
  document.querySelector('meta[name="description"]')?.setAttribute("content",description);
  document.querySelector('meta[property="og:title"]')?.setAttribute("content",document.title);
  document.querySelector('meta[property="og:description"]')?.setAttribute("content",description);
  const controller=new AbortController();relatedController=controller;
  try{const page=await getResources({category_id:value.category_ids?.[0],sort:"popular",limit:7},controller.signal);if(!controller.signal.aborted)related.value=page.items.filter(x=>x.id!==value.id).slice(0,6)}catch{/* Related content is optional. */}
},{immediate:true});
onScopeDispose(()=>relatedController?.abort());
</script>
<template>
  <main class="public-container public-detail">
    <button class="public-back-link" @click="goBack"><span>←</span> 返回内容列表</button>
    <div v-if="loading&&!item" class="public-loading" role="status"><span class="public-loader"></span>正在打开资源…</div>
    <div v-else-if="error" class="public-error" role="alert"><strong>资源暂时无法打开</strong><p>{{error}}</p><button class="public-button public-button--outline" @click="reload">重新加载</button></div>
    <template v-else-if="item">
      <nav class="public-breadcrumb" aria-label="面包屑"><RouterLink to="/">MP</RouterLink><span>/</span><RouterLink v-if="firstCategory" :to="{name:'search',query:{category_id:String(firstCategory.id)}}">{{firstCategory.name}}</RouterLink><span v-else>未分类</span><span>/</span><span>{{item.title}}</span></nav>
      <section class="public-detail-hero public-detail-hero--compact">
        <aside class="public-detail-info">
          <h1>{{item.title}}</h1>
          <p v-if="item.description" class="public-detail-info__description">{{item.description}}</p>
          <div class="public-detail-tags"><RouterLink v-for="c in visibleCategories" :key="c.id" :to="{name:'search',query:{category_id:String(c.id)}}">{{c.name}}</RouterLink><span v-if="!visibleCategories.length">未分类</span></div>
          <div class="public-detail-stats"><div><strong>{{item.assets.length}}</strong><span>文件</span></div><div><strong>{{videos.length}}</strong><span>视频</span></div><div><strong>{{images.length}}</strong><span>图片</span></div><div><strong>{{formatCount(item.views)}}</strong><span>浏览</span></div></div>
        </aside>
      </section>
      <section v-if="videos.length" class="public-detail-section">
        <div class="public-detail-section__heading"><div><h2>视频内容 <span>{{videos.length}}</span></h2></div><small>点击播放 · 默认不自动加载</small></div>
        <div class="public-video-grid">
          <article v-for="asset in visibleVideos" :key="asset.id" class="public-video-card">
            <div class="public-video-card__player"><video controls preload="none" playsinline controlsList="nodownload noremoteplayback" disablePictureInPicture :poster="asset.thumbnail_url" :aria-label="asset.name"><source :src="asset.content_url" :type="asset.mime_type"></video><span v-if="asset.duration_ms" class="public-video-card__duration">{{durationLabel(asset.duration_ms)}}</span></div>
            <div class="public-video-card__caption"><strong>{{asset.name}}</strong><span>{{formatSize(asset.size_bytes)}}</span></div>
          </article>
        </div>
      </section>
      <section v-if="images.length" class="public-detail-section">
        <div class="public-detail-section__heading"><div><h2>图片画廊 <span>{{images.length}}</span></h2></div><small>选择图片查看大图</small></div>
        <div class="public-photo-columns" :style="{ '--photo-column-count': photoColumnCount }">
          <div v-for="(column,columnIndex) in photoColumns" :key="columnIndex" class="public-photo-column">
            <button v-for="asset in column" :key="asset.id" class="public-photo-card" :aria-label="'查看图片 '+asset.name" @click="selected=asset">
              <img v-if="asset.thumbnail_url&&!failedThumbnails.has(asset.id)" :src="asset.thumbnail_url" :alt="asset.name" :width="asset.width||undefined" :height="asset.height||undefined" loading="lazy" decoding="async" @error="failedThumbnails.add(asset.id)">
              <div v-else class="public-photo-placeholder" :style="{ aspectRatio: asset.width>0&&asset.height>0 ? asset.width+' / '+asset.height : '4 / 3' }"><span>MP</span></div>
              <span>{{asset.name}}</span>
            </button>
          </div>
        </div>
      </section>
      <div v-if="shown<Math.max(videos.length,images.length)" class="public-load-more"><button class="public-button public-button--outline" @click="shown+=24">加载更多内容 ↓</button></div>
      <section v-if="related.length" class="public-detail-section public-related">
        <div class="public-detail-section__heading"><div><h2>相似内容</h2></div><RouterLink :to="{name:'search',query:{category_id:firstCategory?String(firstCategory.id):undefined}}">更多同类内容 ↗</RouterLink></div>
        <ResourceGrid :items="related" variant="compact"/>
      </section>
    </template>
    <ImageLightbox v-if="selected" :asset="selected" @close="selected=null"/>
  </main>
</template>
