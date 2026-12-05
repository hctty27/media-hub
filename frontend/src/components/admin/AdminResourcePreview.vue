<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from "vue";
import { getAdminResource } from "../../api/admin";
import { ApiError } from "../../api/client";
import type { MediaAsset, ResourceDetail } from "../../types/resource";
import AdminIcon from "./AdminIcon.vue";
const props=defineProps<{id:string}>();
const emit=defineEmits<{sessionExpired:[]}>();
const detail=ref<ResourceDetail|null>(null);
const loading=ref(false);
const error=ref("");
const kind=ref<"all"|"image"|"video">("all");
const limit=ref(24);
const active=ref<MediaAsset|null>(null);
const player=ref<HTMLElement|null>(null);
const playable=computed(()=>assets.value.filter(a=>!!a.content_url));
const activeIndex=computed(()=>playable.value.findIndex(a=>a.id===active.value?.id));
const failed=ref(new Set<string>());
const mediaError=ref(false);
let request:AbortController|undefined;
const assets=computed(()=>(detail.value?.assets??[]).filter(a=>kind.value==="all"||a.mime_type.startsWith(kind.value+"/")));
const visible=computed(()=>assets.value.slice(0,limit.value));
async function load(){
  request?.abort();
  const controller=new AbortController();request=controller;
  loading.value=true;error.value="";detail.value=null;active.value=null;failed.value=new Set();limit.value=24;
  try{const result=await getAdminResource(props.id,controller.signal);if(!controller.signal.aborted)detail.value=result}
  catch(e){if(!controller.signal.aborted){if(e instanceof ApiError&&e.status===401)emit("sessionExpired");else error.value=e instanceof Error?e.message:"无法加载预览"}}
  finally{if(request===controller)loading.value=false}
}
async function choose(asset:MediaAsset){
  if(!asset.content_url)return;
  mediaError.value=false;active.value=asset;
  await nextTick();
  if(active.value?.id===asset.id)player.value?.scrollIntoView({block:"start",behavior:"auto"});
}
function move(step:number){const next=playable.value[activeIndex.value+step];if(next)void choose(next)}
function closeMedia(){active.value=null;mediaError.value=false}
watch(()=>props.id,()=>{kind.value="all";void load()},{immediate:true});
watch(kind,()=>{limit.value=24;closeMedia()});
onUnmounted(()=>request?.abort());
</script>
<template>
  <section class="admin-private-preview" aria-label="管理员私有预览">
    <div class="admin-preview-note"><AdminIcon name="image" :size="18"/><span>私有预览 · 仅管理员可见 · 不会发布资源或增加浏览量</span></div>
    <div v-if="loading" class="admin-preview-message" role="status">正在加载资源…</div>
    <div v-else-if="error" class="notice error" role="alert">{{error}} <button class="btn" type="button" @click="load">重试</button></div>
    <template v-else-if="detail">
      <div class="admin-preview-heading"><h3>{{detail.title}}</h3><span class="admin-state" :class="{published:detail.published}">{{detail.published?'已发布':'未发布'}}</span></div>
      <p v-if="detail.description" class="admin-preview-description">{{detail.description}}</p>
      <p class="muted">{{detail.category_names?.join("、")||"未分类"}} · {{detail.asset_count}} 个文件</p>
      <div class="admin-preview-filters" role="group" aria-label="媒体类型">
        <button v-for="option in (['all','image','video'] as const)" :key="option" type="button" class="btn" :aria-pressed="kind===option" @click="kind=option">{{option==='all'?'全部 '+detail.asset_count:option==='image'?'图片 '+detail.image_count:'视频 '+detail.video_count}}</button>
      </div>
      <section v-if="active" ref="player" class="admin-preview-player" aria-label="当前媒体">
        <div class="admin-preview-player-head"><strong>{{active.name}}</strong><button class="btn" type="button" @click="closeMedia">关闭</button></div>
        <div v-if="mediaError" class="notice error" role="alert">媒体暂时无法打开，请检查 Drive 授权或文件格式。<button class="btn" type="button" @click="closeMedia">返回</button></div>
        <img v-else-if="active.mime_type.startsWith('image/')" :key="active.id" :src="active.content_url" :alt="active.name" @error="mediaError=true">
        <video v-else-if="active.mime_type.startsWith('video/')" :key="active.id" :src="active.content_url" controls playsinline preload="metadata" @error="mediaError=true"/>
        <div class="admin-preview-player-actions"><button class="btn" type="button" @click="move(-1)" :disabled="activeIndex<=0">上一项</button><span class="muted">{{activeIndex+1}} / {{playable.length}}</span><button class="btn" type="button" @click="move(1)" :disabled="activeIndex>=playable.length-1">下一项</button></div>
      </section>
      <div v-if="!assets.length" class="admin-preview-message">此资源没有对应类型的文件。</div>
      <div v-else class="admin-preview-grid">
        <button v-for="asset in visible" :key="asset.id" class="admin-preview-tile" type="button" :disabled="!asset.content_url" :aria-pressed="active?.id===asset.id" @click="choose(asset)">
          <span class="admin-preview-tile-media"><img v-if="asset.thumbnail_url&&!failed.has(asset.id)" :src="asset.thumbnail_url" loading="lazy" decoding="async" alt="" @error="failed.add(asset.id)"><AdminIcon v-else :name="asset.mime_type.startsWith('video/')?'video':'image'" :size="26"/><span v-if="asset.mime_type.startsWith('video/')" class="admin-preview-video-mark"><AdminIcon name="video" :size="16"/> 视频</span></span>
          <span class="admin-preview-tile-name">{{asset.name}}</span>
        </button>
      </div>
      <button v-if="assets.length>limit" class="btn admin-preview-more" type="button" @click="limit+=24">加载更多（{{visible.length}} / {{assets.length}}）</button>
    </template>
  </section>
</template>
