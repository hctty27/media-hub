<script setup lang="ts">
import type { Performance } from "../../types/admin";
import { formatCount,formatSize } from "../../utils/format";
defineProps<{value:Performance|null;error:string;busy:boolean}>();
defineEmits<{refresh:[]}>();
</script>
<template>
  <section class="admin-card">
    <div class="section-head"><h2 style="margin:0">传输性能（进程启动后）</h2><button class="btn" :disabled="busy" @click="$emit('refresh')">刷新</button></div>
    <div v-if="value" class="admin-status">
      回源平均响应头延迟 {{formatCount(value.average_upstream_ms)}} ms · 回源 {{formatCount(value.upstream_requests)}} 次 ·
      OAuth 刷新 {{formatCount(value.token_refreshes)}} 次 · 缩略图命中 {{formatCount(value.cache_hits)}} / 未命中 {{formatCount(value.cache_misses)}} ·
      缓存 {{formatSize(value.cache_bytes)}} · 活跃原文件请求 {{formatCount(value.active)}} ·
      已传输 {{formatSize(value.bytes)}} · 错误 {{formatCount(value.errors)}} · 429 {{formatCount(value.rate_limits)}}
    </div>
    <div v-else-if="busy" class="admin-status">正在加载性能数据…</div>
    <div v-if="error" class="notice error">{{error}}</div>
  </section>
</template>
