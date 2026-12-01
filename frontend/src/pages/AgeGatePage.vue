<script setup lang="ts">
import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
const route=useRoute();
const router=useRouter();
const leaving=ref(false);
function enter(){
  try{window.sessionStorage.setItem("frame-age-confirmed","yes")}catch{/* Ask again when session storage is unavailable. */}
  const requested=typeof route.query.redirect==="string"?route.query.redirect:"/";
  const destination=requested.startsWith("/")&&!requested.startsWith("//")?requested:"/";
  void router.replace(destination);
}
function leave(){leaving.value=true;window.location.replace("https://www.google.com/")}
</script>
<template>
  <main class="age-gate">
    <div class="age-gate__grain"></div>
    <section class="age-gate__card">
      <div class="age-gate__brand"><span class="public-brand-mark">F</span><span><strong>FRAME</strong><small>PRIVATE MEDIA ARCHIVE</small></span></div>
      <div class="age-gate__rule"><span></span><b>18+</b><span></span></div>
      <p class="age-gate__eyebrow">AGE-RESTRICTED CONTENT</p>
      <h1>这里的内容，<br><em>仅面向成年人。</em></h1>
      <p class="age-gate__description">本网站包含仅限成年用户访问的媒体内容。请确认你已达到所在地区的法定成年年龄，再继续访问。</p>
      <div class="age-gate__actions">
        <button class="public-button public-button--accent" type="button" @click="enter">我已达到所在地区法定成年年龄，继续 <span aria-hidden="true">→</span></button>
        <button class="public-button public-button--quiet" type="button" :disabled="leaving" @click="leave">我未满 18 岁，离开网站</button>
      </div>
      <p class="age-gate__notice">年龄声明原型：当前仅记录本次浏览会话的自我声明，尚未接入第三方年龄核验服务，不代表已满足所有地区的法定年龄验证要求。</p>
      <div class="age-gate__footer"><span>FRAME · PRIVATE BY DESIGN</span><span>CONTENT ACCESS · 18+</span></div>
    </section>
  </main>
</template>
