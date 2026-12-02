<script setup lang="ts">
import { RouterView, useRoute } from "vue-router";
import AppHeader from "./components/AppHeader.vue";
const route = useRoute();
</script>
<template>
  <RouterView v-if="route.name === 'admin' || route.name === 'age-check'" />
  <div v-else class="public-shell">
    <AppHeader />
    <RouterView />
    <footer class="public-footer">
      <div class="public-footer__brand"><img src="/mp-symbol-transparent.webp" alt="MP Adult Media"></div>
      <p>18+ · 仅供达到所在地区法定成年年龄的用户访问。尊重隐私、授权与内容安全。</p>
      <span class="public-footer__copy">© {{ new Date().getFullYear() }} MP</span>
    </footer>
  </div>
</template>
