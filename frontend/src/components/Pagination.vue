<script setup lang="ts">
const props = defineProps<{ total: number; limit: number; offset: number }>();
const emit = defineEmits<{ change: [offset: number] }>();
</script>
<template>
  <div class="button-row pagination" aria-label="分页">
    <button class="btn" :disabled="props.offset === 0" @click="emit('change', Math.max(0, props.offset - props.limit))">上一页</button>
    <span class="muted">{{ props.total ? Math.min(props.offset + 1, props.total) : 0 }}–{{ Math.min(props.offset + props.limit, props.total) }} / {{ props.total }}</span>
    <button class="btn" :disabled="props.offset + props.limit >= props.total" @click="emit('change', props.offset + props.limit)">下一页</button>
  </div>
</template>
