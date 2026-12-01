<script setup lang="ts">
import { ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
const route = useRoute();
const router = useRouter();
const query = ref("");
const menuOpen = ref(false);
const mobileSearchOpen = ref(false);
watch(() => route.fullPath, () => {
  query.value = typeof route.query.q === "string" ? route.query.q : "";
  menuOpen.value = false;
  mobileSearchOpen.value = false;
}, { immediate: true });
function search() {
  void router.push({ name: "search", query: query.value.trim() ? { q: query.value.trim() } : {} });
  menuOpen.value = false;
}
</script>
<template>
  <header class="public-header">
    <div class="public-header__inner">
      <RouterLink class="public-brand" to="/" aria-label="FRAME 首页">
        <span class="public-brand-mark">F</span>
        <span class="public-brand-copy"><strong>FRAME</strong><small>PRIVATE MEDIA ARCHIVE</small></span>
      </RouterLink>
      <nav class="public-nav" aria-label="主导航">
        <RouterLink to="/" exact-active-class="is-active">发现</RouterLink>
        <RouterLink to="/videos" active-class="is-active">视频</RouterLink>
        <RouterLink to="/photos" active-class="is-active">图片</RouterLink>
      </nav>
      <form class="public-header-search" role="search" @submit.prevent="search">
        <span aria-hidden="true">⌕</span>
        <input v-model="query" type="search" placeholder="搜索内容、分类…" aria-label="搜索内容">
        <kbd>↵</kbd>
      </form>
      <div class="public-header__actions">
        <span class="public-age-pill">18+</span>
        <RouterLink class="public-admin-link" to="/admin">管理入口 <span aria-hidden="true">↗</span></RouterLink>
        <button class="public-icon-button public-mobile-search" type="button" aria-label="打开搜索" :aria-expanded="mobileSearchOpen" @click="mobileSearchOpen=!mobileSearchOpen">⌕</button>
        <button class="public-icon-button public-menu-button" type="button" aria-label="切换导航菜单" :aria-expanded="menuOpen" @click="menuOpen=!menuOpen">{{ menuOpen ? '×' : '☰' }}</button>
      </div>
    </div>
    <form v-if="mobileSearchOpen" class="public-mobile-search-panel" role="search" @submit.prevent="search">
      <input v-model="query" type="search" placeholder="搜索内容、分类…" aria-label="搜索内容">
      <button class="public-button public-button--accent" type="submit">搜索</button>
    </form>
    <nav v-if="menuOpen" class="public-mobile-menu" aria-label="移动端导航">
      <RouterLink to="/">发现首页</RouterLink>
      <RouterLink to="/videos">视频资源</RouterLink>
      <RouterLink to="/photos">图片画廊</RouterLink>
      <RouterLink to="/admin">管理入口</RouterLink>
    </nav>
  </header>
</template>
