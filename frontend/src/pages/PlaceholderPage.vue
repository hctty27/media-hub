<script setup lang="ts">
import { RouterLink } from "vue-router";

defineProps<{
  title: string;
  description: string;
}>();
</script>

<template>
  <main class="migration-page">
    <section class="migration-panel">
      <a class="brand" href="/" aria-label="FRAME 首页">
        <span class="brand-mark">F</span>
        <span class="brand-copy">
          <strong>FRAME</strong>
          <small>MEDIA COLLECTION</small>
        </span>
      </a>

      <p class="eyebrow">FRONTEND FOUNDATION</p>
      <h1>{{ title }}</h1>
      <p class="description">{{ description }}</p>

      <div class="migration-notice">
        <span class="notice-indicator" aria-hidden="true"></span>
        <p>
          Vue 3 + TypeScript + Vite 工程已建立。当前线上页面仍由原有 Go 前端提供，
          业务页面将在后续阶段逐步迁移。
        </p>
      </div>

      <nav class="preview-nav" aria-label="前端路由预览">
        <RouterLink to="/">发现</RouterLink>
        <RouterLink to="/videos">视频</RouterLink>
        <RouterLink to="/photos">图片</RouterLink>
        <RouterLink to="/admin">管理后台</RouterLink>
      </nav>
    </section>
  </main>
</template>
