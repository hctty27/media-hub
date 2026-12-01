<script setup lang="ts">
import { computed } from "vue";
const props=withDefaults(defineProps<{name:string;size?:number;strokeWidth?:number}>(),{size:18,strokeWidth:1.8});
const shapes:Record<string,string[]> = {
  overview:["M3 3h8v8H3z","M13 3h8v5h-8z","M13 10h8v11h-8z","M3 13h8v8H3z"],
  resources:["M4 4h16v16H4z","M8 8h8","M8 12h8","M8 16h5"],
  categories:["M4 4h7v7H4z","M13 4h7v7h-7z","M4 13h7v7H4z","M13 13h7v7h-7z"],
  sync:["M20 7v5h-5","M4 17v-5h5","M5.6 9A7 7 0 0 1 18.4 7L20 12","M4 12l1.6 5A7 7 0 0 0 18.4 15"],
  drive:["m3 17 5-9 4 7-5 9z","m13 2 5 9h-8L5 2z","m13 17h8l-5 9H8z"],
  performance:["M3 3v18h18","m7 14 4-4 3 3 6-7","M20 6v4h-4"],
  search:["m21 21-4.3-4.3","M11 19a8 8 0 1 1 0-16 8 8 0 0 1 0 16z"],
  grid:["M3 3h8v8H3z","M13 3h8v8h-8z","M3 13h8v8H3z","M13 13h8v8h-8z"],
  list:["M8 6h13","M8 12h13","M8 18h13","M3 6h.01","M3 12h.01","M3 18h.01"],
  edit:["m16 4 4 4-12 12H4v-4z","m14 6 4 4"],
  external:["M14 3h7v7","M10 14 21 3","M21 14v7h-7","M3 10v11h11"],
  logout:["M10 17l5-5-5-5","M15 12H3","M12 3h7a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-7"],
  image:["M4 4h16v16H4z","m4 16 5-5 4 4 3-3 4 4","M14 9h.01"],
  video:["M4 5h11v14H4z","m15 10 5-3v10l-5-3z"],
  check:["m5 12 4 4L19 6"],
  close:["m18 6-12 12","m6 6 12 12"],
  refresh:["M20 7v5h-5","M4 17v-5h5","M5.6 9A7 7 0 0 1 18.4 7","M4 12l1.6 5A7 7 0 0 0 18.4 15"],
  chevron:["m9 18 6-6-6-6"],
  filter:["M4 5h16","M7 12h10","M10 19h4"],
  cloud:["M7 18a4 4 0 1 1 .6-7.95A5.5 5.5 0 0 1 18 9a4.5 4.5 0 0 1 0 9z"],
  help:["M9.1 9a3 3 0 0 1 5.8 1c0 2-3 3-3 3","M12 17h.01","M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0z"]
};
const paths=computed(()=>shapes[props.name]??shapes.help);
</script>
<template>
  <svg :width="size" :height="size" viewBox="0 0 24 24" fill="none" stroke="currentColor" :stroke-width="strokeWidth" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">
    <path v-for="(d,i) in paths" :key="i" :d="d"/>
  </svg>
</template>
