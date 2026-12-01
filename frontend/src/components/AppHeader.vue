<script setup lang="ts">
import { ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
const route = useRoute();
const router = useRouter();
const query = ref("");
const menuOpen = ref(false);
watch(() => route.fullPath, () => {
  query.value = typeof route.query.q === "string" ? route.query.q : "";
  menuOpen.value = false;
}, { immediate: true });
function search() {
  void router.push({ name: "search", query: { q: query.value.trim() } });
}
</script>
<template>
  <header class="topbar">
    <RouterLink class="brand" to="/"><span class="brand-mark">F</span><span><span class="brand-name">FRAME</span><span class="brand-sub">MEDIA COLLECTION</span></span></RouterLink>
    <nav class="main-nav" aria-label="主导航">
      <RouterLink to="/" exact-active-class="active">发现</RouterLink><RouterLink to="/videos" active-class="active">视频</RouterLink><RouterLink to="/photos" active-class="active">图片</RouterLink>
    </nav>
    <form class="header-search" @submit.prevent="search"><span class="search-icon">⌕</span><input v-model="query" type="search" placeholder="搜索资源、分类或标签…" aria-label="搜索资源"></form>
    <RouterLink class="admin-link" to="/admin">管理后台 ↗</RouterLink>
    <button class="mobile-menu" aria-label="菜单" :aria-expanded="menuOpen" @click="menuOpen = !menuOpen">☰</button>
    <nav v-if="menuOpen" class="mobile-dropdown" aria-label="移动端导航">
      <RouterLink to="/">发现</RouterLink><RouterLink to="/videos">视频</RouterLink><RouterLink to="/photos">图片</RouterLink><RouterLink to="/admin">管理后台</RouterLink>
      <form @submit.prevent="search"><input v-model="query" type="search" placeholder="搜索资源" aria-label="搜索资源"><button class="btn" type="submit">搜索</button></form>
    </nav>
  </header>
</template>
