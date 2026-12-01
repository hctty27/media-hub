<script setup lang="ts">
import { RouterView } from "vue-router";
import AppHeader from "./components/AppHeader.vue";
</script>
<template>
  <div class="site-shell">
    <AppHeader />
    <RouterView />
    <footer class="container site-footer"><span>FRAME · A PLACE FOR VISUAL DISCOVERY</span><span>仅展示管理员明确发布的公开资源</span></footer>
  </div>
</template>
