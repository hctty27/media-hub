<script setup lang="ts">
import { RouterLink } from "vue-router";
defineProps<{ title:string; description:string }>();
</script>
<template>
  <main class="public-container public-notfound">
    <div class="public-empty" role="status">
      <span class="public-empty__mark" aria-hidden="true">MP</span>
      <h1 class="public-notfound__title">{{title}}</h1>
      <p>{{description}}</p>
      <RouterLink class="public-button public-button--accent" to="/">返回首页</RouterLink>
    </div>
  </main>
</template>
