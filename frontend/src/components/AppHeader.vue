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
      <RouterLink class="public-brand" to="/" aria-label="MP 首页">
        <span class="public-brand-mark">MP</span>
        <span class="public-brand-copy"><strong>MP</strong><small>MEDIA PLATFORM</small></span>
      </RouterLink>
      <nav class="public-nav" aria-label="主导航">
        <RouterLink to="/" exact-active-class="is-active">发现</RouterLink>
        <RouterLink to="/search" active-class="is-active">全部资源</RouterLink>
      </nav>
      <form class="public-header-search" role="search" @submit.prevent="search">
        <span aria-hidden="true">⌕</span>
        <input v-model="query" type="search" placeholder="搜索内容、分类…" aria-label="搜索内容">
        <button class="public-header-search-submit" type="submit" aria-label="提交搜索">搜索</button>
      </form>
      <div class="public-header__actions">
        <span class="public-age-pill">18+</span>
        <button class="public-icon-button public-mobile-search" type="button" aria-label="打开搜索" :aria-expanded="mobileSearchOpen" @click="mobileSearchOpen=!mobileSearchOpen">⌕</button>
      </div>
    </div>
    <form v-if="mobileSearchOpen" class="public-mobile-search-panel" role="search" @submit.prevent="search">
      <input v-model="query" type="search" placeholder="搜索内容、分类…" aria-label="搜索内容">
      <button class="public-button public-button--accent" type="submit">搜索</button>
    </form>
  </header>
</template>
