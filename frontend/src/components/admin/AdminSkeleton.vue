<script setup lang="ts">
withDefaults(defineProps<{variant?:"panel"|"metrics"|"rows";count?:number}>(),{variant:"panel",count:4});
</script>
<template>
  <div class="admin-skeleton" :class="'is-'+variant" aria-hidden="true">
    <template v-if="variant==='metrics'">
      <div v-for="i in count" :key="i" class="admin-skeleton-metric"><i/><b/><small/></div>
    </template>
    <template v-else-if="variant==='rows'">
      <div v-for="i in count" :key="i" class="admin-skeleton-row"><i/><span><b/><small/></span><em/></div>
    </template>
    <template v-else><i/><b/><small/><small/></template>
  </div>
</template>
