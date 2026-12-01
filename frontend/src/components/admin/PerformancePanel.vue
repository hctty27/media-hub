<script setup lang="ts">
import { computed } from "vue";
import type { Performance } from "../../types/admin";
import { formatCount,formatSize } from "../../utils/format";
const props=defineProps<{value:Performance|null;error:string;busy:boolean}>();
defineEmits<{refresh:[]}>();
const metrics=computed(()=>{const v=props.value;if(!v)return [];return [{label:"平均回源响应头延迟",value:formatCount(v.average_upstream_ms)+" ms"},{label:"回源请求",value:formatCount(v.upstream_requests)},{label:"缩略图缓存命中率",value:v.cache_hits+v.cache_misses?((v.cache_hits/(v.cache_hits+v.cache_misses))*100).toFixed(1)+"%":"—"},{label:"缓存命中 / 未命中",value:formatCount(v.cache_hits)+" / "+formatCount(v.cache_misses)},{label:"缓存大小",value:formatSize(v.cache_bytes)},{label:"已传输",value:formatSize(v.bytes)},{label:"活跃原文件请求",value:formatCount(v.active)},{label:"媒体请求",value:formatCount(v.media_requests)},{label:"OAuth 刷新",value:formatCount(v.token_refreshes)},{label:"错误",value:formatCount(v.errors)},{label:"429 限流",value:formatCount(v.rate_limits)}]});
</script>
<template>
  <section class="admin-card">
    <div class="section-head"><h2 style="margin:0">传输性能（进程启动后）</h2><button class="btn" :disabled="busy" @click="$emit('refresh')">刷新</button></div>
    <div v-if="value" class="admin-metrics"><div v-for="item in metrics" :key="item.label" class="admin-metric"><span>{{item.label}}</span><strong>{{item.value}}</strong></div></div>
    <div v-else-if="busy" class="admin-status">正在加载性能数据…</div>
    <div v-if="error" class="notice error">{{error}}</div>
  </section>
</template>
