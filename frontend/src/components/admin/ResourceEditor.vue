<script setup lang="ts">
import { computed,reactive,ref,watch } from "vue";
import type { CategoryNode, ResourceCard } from "../../types/resource";
import type { ResourceUpdate } from "../../types/admin";
import { formatCount } from "../../utils/format";
import CategorySelector from "./CategorySelector.vue";
import AdminResourcePreview from "./AdminResourcePreview.vue";
const props=defineProps<{item:ResourceCard;busy:boolean;expanded?:boolean;initialMode?:"edit"|"preview";categories?:CategoryNode[];canAdvance?:boolean}>();
const emit=defineEmits<{save:[id:string,update:ResourceUpdate,advance?:boolean];dirtyChange:[value:boolean];sessionExpired:[]}>();
function fromItem(x:ResourceCard=props.item):ResourceUpdate {
  return {title:x.title,description:x.description,category:x.category,category_ids:[...(x.category_ids??[])].sort((a,b)=>a-b),published:!!x.published,featured:x.featured};
}
const form=reactive(fromItem());
const failed=ref(false);
const mode=ref<"edit"|"preview">(props.initialMode??"edit");
watch(()=>props.item,(_next,previous)=>{if(JSON.stringify(form)===JSON.stringify(fromItem(previous))) Object.assign(form,fromItem());failed.value=false});
const dirty=computed(()=>JSON.stringify(form)!==JSON.stringify(fromItem()));
watch(dirty,value=>emit("dirtyChange",value),{immediate:true});
function submit(event:SubmitEvent){emit("save",props.item.id,{...form,title:form.title.trim(),category:form.category.trim(),category_ids:[...(form.category_ids??[])]},(event.submitter as HTMLElement|null)?.dataset.advance==="true")}
</script>
<template>
  <article class="admin-resource">
    <div class="admin-resource-top">
      <img v-if="item.cover_url && !failed" class="admin-thumb" :src="item.cover_url" loading="lazy" decoding="async" alt="" @error="failed=true">
      <div v-else class="admin-thumb"></div>
      <div class="admin-editor-summary"><div class="admin-resource-title">{{item.title}}</div><div class="admin-resource-meta">{{item.category_names?.join("、")||"未分类"}} · {{item.asset_count}} 文件 · {{item.image_count}} 图片 · {{item.video_count}} 视频 · {{formatCount(item.views)}} 浏览</div></div>
      <div class="admin-actions"><span class="tag">{{item.published?'已公开':'未公开'}}</span><a v-if="item.published" class="btn" :href="'/resources/'+encodeURIComponent(item.slug)" target="_blank" rel="noopener">公开页面 ↗</a></div>
    </div>
    <div class="admin-editor-tabs" role="group" aria-label="资源操作"><button class="btn" :aria-pressed="mode==='preview'" type="button" @click="mode='preview'">私有预览</button><button class="btn" :aria-pressed="mode==='edit'" type="button" @click="mode='edit'">编辑信息<span v-if="dirty"> · 未保存</span></button></div>
    <AdminResourcePreview v-if="mode==='preview'" :id="item.id" @session-expired="emit('sessionExpired')"/>
    <form v-else class="admin-edit" @submit.prevent="submit">
        <label class="admin-editor-field"><span>资源标题</span><input v-model="form.title" class="field" maxlength="180" placeholder="资源标题" required :disabled="busy"></label>
        <div class="admin-editor-field"><span>所属二级分类（可多选）</span><CategorySelector :items="categories??[]" :model-value="form.category_ids??[]" :disabled="busy" @update:model-value="form.category_ids=$event"/></div>
        <label class="admin-editor-field"><span>资源描述</span><textarea v-model="form.description" maxlength="3000" placeholder="资源描述" :disabled="busy"></textarea></label>
        <label class="checkline"><input v-model="form.published" type="checkbox" :disabled="busy"> 发布到公开网站</label>
        <label class="checkline"><input v-model="form.featured" type="checkbox" :disabled="busy"> 首页精选</label>
        <div class="admin-editor-actions"><button class="btn btn-primary" type="submit" :disabled="busy || !dirty">{{busy?'保存中…':'保存修改'}}</button>
        <button v-if="canAdvance" class="btn" type="submit" data-advance="true" :disabled="busy || !dirty">保存并下一条</button><button class="btn" type="button" :disabled="busy || !dirty" @click="Object.assign(form,fromItem())">撤销修改</button></div>
    </form>
  </article>
</template>
