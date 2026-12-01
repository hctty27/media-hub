<script setup lang="ts">
import { nextTick,ref,watch } from "vue";
const props=withDefaults(defineProps<{modelValue:boolean;title:string;description:string;confirmLabel?:string;cancelLabel?:string;busy?:boolean;tone?:"default"|"danger"}>(),{confirmLabel:"确认",cancelLabel:"取消",busy:false,tone:"default"});
const emit=defineEmits<{ "update:modelValue":[value:boolean];confirm:[] }>();
const dialog=ref<HTMLDialogElement|null>(null);
watch(()=>props.modelValue,async open=>{
  await nextTick();
  if(!dialog.value)return;
  if(open&&!dialog.value.open)dialog.value.showModal();
  else if(!open&&dialog.value.open)dialog.value.close();
},{immediate:true});
function close(){emit("update:modelValue",false)}
function onClose(){if(props.modelValue)close()}
</script>
<template>
  <dialog ref="dialog" class="admin-confirm" @close="onClose" @cancel.prevent="close">
    <form @submit.prevent="emit('confirm')">
      <div class="admin-confirm-mark" :class="{danger:tone==='danger'}"><span aria-hidden="true">{{tone==='danger'?'!':'?'}}</span></div>
      <h2>{{title}}</h2>
      <p>{{description}}</p>
      <slot/>
      <div class="button-row admin-confirm-actions">
        <button class="btn" type="button" @click="close" :disabled="busy">{{cancelLabel}}</button>
        <button class="btn" :class="tone==='danger'?'btn-danger':'btn-primary'" type="submit" :disabled="busy">{{busy?'处理中…':confirmLabel}}</button>
      </div>
    </form>
  </dialog>
</template>
