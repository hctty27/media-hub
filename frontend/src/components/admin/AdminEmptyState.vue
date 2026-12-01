<script setup lang="ts">
import AdminIcon from "./AdminIcon.vue";
withDefaults(defineProps<{title:string;description?:string;icon?:string}>(),{description:"",icon:"resources"});
</script>
<template>
  <section class="admin-empty-state" role="status">
    <span class="admin-empty-icon"><AdminIcon :name="icon" :size="22"/></span>
    <strong>{{title}}</strong>
    <p v-if="description">{{description}}</p>
    <slot/>
  </section>
</template>
