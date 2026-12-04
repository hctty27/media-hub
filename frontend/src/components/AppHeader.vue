<script setup lang="ts">
import { ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
const route = useRoute();
const router = useRouter();
const query = ref("");
const mobileSearchOpen = ref(false);
watch(() => route.fullPath, () => {
  query.value = typeof route.query.q === "string" ? route.query.q : "";
  mobileSearchOpen.value = false;
}, { immediate: true });
function search() {
  mobileSearchOpen.value = false;
  void router.push({ name: "search", query: query.value.trim() ? { q: query.value.trim() } : {} });
}
</script>
<template>
  <header class="public-header">
    <div class="public-header__inner">
      <RouterLink class="public-brand" to="/" aria-label="MP 成人媒体首页">
        <img class="public-brand-logo" src="/mp-symbol-transparent.webp" alt="MP Adult Media">
      </RouterLink>
      <nav class="public-nav" aria-label="主导航">
        <RouterLink to="/" exact-active-class="is-active">发现</RouterLink>
        <RouterLink to="/search" active-class="is-active">全部资源</RouterLink>
      </nav>
      <form class="public-header-search" role="search" @submit.prevent="search">
        <svg class="public-header-search__icon" viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true" focusable="false"><circle cx="10.5" cy="10.5" r="6.5"/><path d="m15.5 15.5 5 5"/></svg>
        <input v-model="query" type="search" placeholder="搜索内容、分类…" aria-label="搜索内容">
        <button class="public-header-search-submit" type="submit" aria-label="提交搜索">搜索</button>
      </form>
      <div class="public-header__actions">
        <button class="public-icon-button public-mobile-search" type="button" aria-label="打开搜索" :aria-expanded="mobileSearchOpen" @click="mobileSearchOpen=!mobileSearchOpen"><svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true" focusable="false"><circle cx="10.5" cy="10.5" r="6.5"/><path d="m15.5 15.5 5 5"/></svg></button>
      </div>
    </div>
    <form v-if="mobileSearchOpen" class="public-mobile-search-panel" role="search" @submit.prevent="search">
      <input v-model="query" type="search" placeholder="搜索内容、分类…" aria-label="搜索内容">
      <button class="public-button public-button--accent" type="submit">搜索</button>
    </form>
  </header>
</template>
