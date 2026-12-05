<script setup lang="ts">
import { computed, ref } from "vue";
import type { CategoryNode } from "../../types/resource";
const props=defineProps<{items:CategoryNode[];modelValue:number[];disabled?:boolean;allowInactive?:boolean}>();
const emit=defineEmits<{"update:modelValue":[number[]]}>();
const search=ref("");
const keyword=computed(()=>search.value.trim().toLocaleLowerCase());
const groups=computed(()=>props.items.filter(c=>c.level===1).map(parent=>({
  parent,children:props.items.filter(c=>c.parent_id===parent.id&&(props.allowInactive||parent.enabled&&c.enabled||props.modelValue.includes(c.id)))
    .filter(c=>!keyword.value||parent.name.toLocaleLowerCase().includes(keyword.value)||c.name.toLocaleLowerCase().includes(keyword.value))
})).filter(g=>g.children.length));
function toggle(id:number,checked:boolean){
  const next=new Set(props.modelValue);
  if(checked)next.add(id);else next.delete(id);
  emit("update:modelValue",[...next].sort((a,b)=>a-b));
}
</script>
<template>
  <div class="taxonomy-selector">
    <div class="taxonomy-selection"><strong>已选择 {{modelValue.length}} 项</strong><button type="button" class="btn" :disabled="disabled||!modelValue.length" @click="emit('update:modelValue',[])">清空</button></div>
    <div v-if="modelValue.length" class="taxonomy-selected">
      <button v-for="id in modelValue" :key="id" type="button" class="btn" :disabled="disabled" @click="toggle(id,false)">{{items.find(c=>c.id===id)?.name??'分类 #'+id}} ×</button>
    </div>
    <input v-model="search" type="search" placeholder="搜索分类" aria-label="搜索分类" :disabled="disabled">
    <p v-if="!groups.length" class="muted">暂无匹配的二级分类，请先在分类管理中创建。</p>
    <div v-for="{parent,children} in groups" :key="parent.id" class="taxonomy-group">
      <strong>{{parent.name}} <small v-if="!parent.enabled" class="muted">（已停用）</small></strong>
      <div class="taxonomy-options">
        <label v-for="child in children" :key="child.id" class="checkline">
          <input type="checkbox" :checked="modelValue.includes(child.id)" :disabled="disabled||(!allowInactive&&(!parent.enabled||!child.enabled)&&!modelValue.includes(child.id))" @change="toggle(child.id,($event.target as HTMLInputElement).checked)">
          {{child.name}}<small v-if="!child.enabled" class="muted">（已停用）</small>
        </label>
      </div>
    </div>
  </div>
</template>
<style scoped>
.taxonomy-selector{display:grid;gap:.7rem;min-width:0}
.taxonomy-selection{display:flex;align-items:center;justify-content:space-between;gap:.5rem}
.taxonomy-selected{display:flex;flex-wrap:wrap;gap:.35rem}
.taxonomy-group{display:grid;gap:.55rem;padding:.65rem 0;border-top:1px solid var(--admin-border,#8884)}
.taxonomy-options{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(140px,100%),1fr));gap:.5rem}
.taxonomy-options label{overflow-wrap:anywhere}
</style>
