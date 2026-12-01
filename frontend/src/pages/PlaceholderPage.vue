<script setup lang="ts">
import { RouterLink } from "vue-router";
defineProps<{ title:string; description:string }>();
</script>
<template><main class="container"><div class="page-heading"><h1>{{title}}</h1><p>{{description}}</p><RouterLink class="btn" to="/">返回首页</RouterLink></div></main></template>
