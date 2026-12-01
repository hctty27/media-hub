<script setup lang="ts">
const props = defineProps<{ total: number; limit: number; offset: number }>();
const emit = defineEmits<{ change: [offset: number] }>();
</script>
<template>
  <nav v-if="total>limit" class="public-pagination" aria-label="资源分页">
    <button class="public-button public-button--outline" :disabled="offset===0" @click="emit('change',Math.max(0,offset-limit))">← 上一页</button>
    <span>{{ total ? Math.min(offset+1,total) : 0 }}–{{ Math.min(offset+limit,total) }} <i>/</i> {{ total }}</span>
    <button class="public-button public-button--outline" :disabled="offset+limit>=total" @click="emit('change',offset+limit)">下一页 →</button>
  </nav>
</template>
