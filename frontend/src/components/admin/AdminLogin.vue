<script setup lang="ts">
import { ref } from "vue";
defineProps<{ busy:boolean; error:string }>();
const emit=defineEmits<{login:[password:string]}>();
const password=ref("");
function submit() {
  if (!password.value) return;
  emit("login",password.value);
  password.value="";
}
</script>
<template>
  <main class="container">
    <section class="login-card">
      <div class="brand-mark">F</div><div class="eyebrow" style="margin-top:17px">PRIVATE ADMIN AREA</div>
      <h1>管理后台</h1><p>登录后可以连接 Google Drive、同步资源并控制哪些内容对公众开放。</p>
      <form @submit.prevent="submit">
        <input v-model="password" type="password" autocomplete="current-password" placeholder="管理员密码" aria-label="管理员密码" required :disabled="busy">
        <button class="btn btn-primary" style="width:100%" :disabled="busy">{{busy?'正在登录…':'登录管理后台'}}</button>
      </form>
      <div v-if="error" class="notice error" role="alert">{{error}}</div>
    </section>
  </main>
</template>
