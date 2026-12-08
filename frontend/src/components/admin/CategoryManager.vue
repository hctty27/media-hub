<script setup lang="ts">
import {computed,ref,reactive,onUnmounted} from "vue";
import type {CategoryNode} from "../../types/resource";
import * as api from "../../api/admin";
import {ApiError} from "../../api/client";
const props=defineProps<{items:CategoryNode[];error:string}>();
const emit=defineEmits<{refresh:[];sessionExpired:[]}>();
const roots=computed(()=>props.items.filter(c=>c.level===1));
const editing=ref<number|null>(null);
const open=ref(false);
const busy=ref(false);
const error=ref("");
const level=ref<1|2>(1);
const form=reactive<api.CategoryInput>({name:"",parent_id:null,sort_order:0,enabled:true});
const scope=new AbortController();
onUnmounted(()=>scope.abort());
function begin(root:number|null=null,item?:CategoryNode){
  editing.value=item?.id??null;
  level.value=item?.level??(root===null?1:2);
  Object.assign(form,{name:item?.name??"",parent_id:item?.parent_id??root,sort_order:item?.sort_order??0,enabled:item?.enabled??true});
  error.value="";open.value=true;
}
function fail(e:unknown){if(scope.signal.aborted)return;if(e instanceof ApiError&&e.status===401)emit("sessionExpired");else error.value=e instanceof Error?e.message:"操作失败"}
async function save(){
  if(busy.value||!form.name.trim()||(level.value===2&&form.parent_id===null))return;
  busy.value=true;error.value="";
  try{
    const input={...form,name:form.name.trim(),parent_id:level.value===1?null:form.parent_id};
    if(editing.value===null)await api.createCategory(input,scope.signal);else await api.updateCategory(editing.value,input,scope.signal);
    if(!scope.signal.aborted){open.value=false;emit("refresh")}
  }catch(e){fail(e)}finally{busy.value=false}
}
async function remove(item:CategoryNode){
  if(busy.value||item.count||props.items.some(c=>c.parent_id===item.id)||!window.confirm("确定删除分类「"+item.name+"」？"))return;
  busy.value=true;error.value="";
  try{await api.deleteCategory(item.id,scope.signal);if(!scope.signal.aborted)emit("refresh")}
  catch(e){fail(e)}finally{busy.value=false}
}
</script>
<template>
  <section class="admin-card">
    <div class="section-head"><div><h2>两级分类管理</h2><p class="muted">创建一级分组和二级分类。目录只选择二级分类，可多选。</p></div><div class="taxonomy-actions"><button class="btn" :disabled="busy" @click="emit('refresh')">刷新</button><button class="btn btn-primary" :disabled="busy" @click="begin()">新增一级分类</button></div></div>
    <p v-if="error||props.error" class="notice error" role="alert">{{error||props.error}}</p>
    <form v-if="open" class="taxonomy-form" @submit.prevent="save">
      <h3>{{editing===null?'新增':'编辑'}}{{level===1?'一级':'二级'}}分类</h3>
      <label>分类名称<input v-model="form.name" required maxlength="80" placeholder="分类名称" :disabled="busy"></label>
      <label v-if="level===2">所属一级分类<select v-model="form.parent_id" required :disabled="busy"><option v-for="root in roots" :key="root.id" :value="root.id">{{root.name}}</option></select></label>
      <label>排序（越小越靠前）<input v-model.number="form.sort_order" type="number" step="1" :disabled="busy"></label>
      <label class="checkline"><input v-model="form.enabled" type="checkbox" :disabled="busy">启用</label>
      <div class="taxonomy-actions"><button class="btn btn-primary" :disabled="busy" type="submit">保存分类</button><button class="btn" type="button" :disabled="busy" @click="open=false">取消</button></div>
    </form>
    <p v-if="!roots.length" class="muted">还没有分类，请先新增一级分类。</p>
    <section v-for="root in roots" :key="root.id" class="taxonomy-root">
      <div class="taxonomy-row"><RouterLink :to="{name:'admin',query:{tab:'resources',category_id:String(root.id)}}"><strong>{{root.name}}</strong> <small>{{root.count}} 条目录{{root.enabled?'':' · 停用'}}</small></RouterLink>
        <div class="taxonomy-actions"><button class="btn" :disabled="busy" @click="begin(root.id)">新增二级</button><button class="btn" :disabled="busy" @click="begin(null,root)">编辑</button><button class="btn" :disabled="busy||root.count>0||items.some(c=>c.parent_id===root.id)" @click="remove(root)">删除</button></div></div>
      <div v-for="child in items.filter(c=>c.parent_id===root.id)" :key="child.id" class="taxonomy-row taxonomy-child">
        <RouterLink :to="{name:'admin',query:{tab:'resources',category_id:String(child.id)}}">{{child.name}} <small>{{child.count}} 条目录{{child.enabled?'':' · 停用'}}</small></RouterLink>
        <div class="taxonomy-actions"><button class="btn" :disabled="busy" @click="begin(root.id,child)">编辑</button><button class="btn" :disabled="busy||child.count>0" @click="remove(child)">删除</button></div>
      </div>
    </section>
  </section>
</template>
<style scoped>
.taxonomy-form{display:grid;gap:.75rem;padding:1rem;border:1px solid var(--admin-border,#8885);border-radius:.5rem;margin-block:1rem}
.taxonomy-form label:not(.checkline){display:grid;gap:.35rem}
.taxonomy-root{border-top:1px solid var(--admin-border,#8884);padding-block:.65rem}
.taxonomy-row{display:flex;align-items:center;justify-content:space-between;gap:.5rem;flex-wrap:wrap;padding:.45rem 0;overflow-wrap:anywhere}
.taxonomy-row small{display:block;opacity:.7}
.taxonomy-child{padding-inline-start:1rem}
.taxonomy-actions{display:flex;gap:.35rem;flex-wrap:wrap}
</style>
