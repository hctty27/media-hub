<script setup lang="ts">
import { ref } from "vue";
import AdminIcon from "./AdminIcon.vue";
const props=defineProps<{ busy:boolean; error:string }>();
const emit=defineEmits<{login:[password:string]}>();
const password=ref("");
function submit() {
  if (!password.value || props.busy) return;
  emit("login",password.value);
  password.value="";
}
</script>
<template>
  <section class="admin-login-card">
    <div class="admin-login-brand"><span class="admin-brand-mark">M</span><span><strong>MediaHub</strong><small>管理工作台</small></span></div>
    <div class="admin-login-icon"><AdminIcon name="cloud" :size="22"/></div>
    <div class="eyebrow">PRIVATE WORKSPACE</div>
    <h1>欢迎回来</h1>
    <p>登录后管理媒体资源、同步任务与公开内容。</p>
    <form @submit.prevent="submit">
      <label for="admin-password">管理员密码</label>
      <input id="admin-password" v-model="password" type="password" autocomplete="current-password" placeholder="输入管理员密码" required :disabled="busy">
      <button class="btn btn-primary" type="submit" :disabled="busy||!password">{{busy?'正在验证…':'登录管理后台'}}</button>
    </form>
    <div v-if="error" class="notice error" role="alert">{{error}}</div>
    <div class="admin-login-foot"><AdminIcon name="check" :size="14"/> 安全会话 · 仅管理员可访问</div>
  </section>
</template>
