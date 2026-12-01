<script setup lang="ts">
import { computed,reactive,ref,watch } from "vue";
import type { ResourceCard } from "../../types/resource";
import type { ResourceUpdate } from "../../types/admin";
import { formatCount } from "../../utils/format";
const props=defineProps<{item:ResourceCard;busy:boolean;expanded?:boolean}>();
const emit=defineEmits<{save:[id:string,update:ResourceUpdate]}>();
function fromItem(x:ResourceCard=props.item):ResourceUpdate {
  return {title:x.title,description:x.description,category:x.category,published:!!x.published,featured:x.featured};
}
const form=reactive(fromItem());
const failed=ref(false);
watch(()=>props.item,(_next,previous)=>{if(JSON.stringify(form)===JSON.stringify(fromItem(previous))) Object.assign(form,fromItem());failed.value=false});
const dirty=computed(()=>JSON.stringify(form)!==JSON.stringify(fromItem()));
function submit(){emit("save",props.item.id,{...form,title:form.title.trim(),category:form.category.trim()})}
</script>
<template>
  <article class="admin-resource">
    <div class="admin-resource-top">
      <img v-if="item.cover_url && !failed" class="admin-thumb" :src="item.cover_url" loading="lazy" decoding="async" alt="" @error="failed=true">
      <div v-else class="admin-thumb"></div>
      <div><div class="admin-resource-title">{{item.title}}</div><div class="admin-resource-meta">{{item.category}} · {{item.asset_count}} 文件 · {{item.image_count}} 图片 · {{item.video_count}} 视频 · {{formatCount(item.views)}} 浏览</div></div>
      <div class="admin-actions"><span class="tag">{{item.published?'已公开':'未公开'}}</span><a v-if="item.published" class="btn" :href="'/resources/'+encodeURIComponent(item.slug)" target="_blank" rel="noopener">预览 ↗</a></div>
    </div>
    <details :open="expanded || undefined" style="margin-top:11px">
      <summary class="muted" style="cursor:pointer">编辑展示信息<span v-if="dirty"> · 未保存</span></summary>
      <form class="admin-edit" @submit.prevent="submit">
        <input v-model="form.title" class="field" maxlength="180" placeholder="资源标题" aria-label="资源标题" required :disabled="busy">
        <input v-model="form.category" class="field" maxlength="48" placeholder="分类" aria-label="分类" required :disabled="busy">
        <textarea v-model="form.description" maxlength="3000" placeholder="资源描述" aria-label="资源描述" :disabled="busy"></textarea>
        <label class="checkline"><input v-model="form.published" type="checkbox" :disabled="busy"> 发布到公开网站</label>
        <label class="checkline"><input v-model="form.featured" type="checkbox" :disabled="busy"> 首页精选</label>
        <button class="btn btn-primary" type="submit" :disabled="busy || !dirty">{{busy?'保存中…':'保存修改'}}</button>
        <button class="btn" type="button" :disabled="busy || !dirty" @click="Object.assign(form,fromItem())">撤销未保存修改</button>
      </form>
    </details>
  </article>
</template>
