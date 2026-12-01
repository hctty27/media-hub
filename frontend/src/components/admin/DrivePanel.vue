<script setup lang="ts">
import { computed,ref,watch } from "vue";
import type { DriveStatus,SyncStatus } from "../../types/admin";
import AdminConfirmDialog from "./AdminConfirmDialog.vue";
const props=defineProps<{drive:DriveStatus;sync:SyncStatus|null;busy:boolean;pollError:string}>();
const emit=defineEmits<{save:[folder:string];disconnect:[];sync:[]}>();
const root=ref(props.drive.root_folder_id);
const disconnectOpen=ref(false);
watch(()=>props.drive.root_folder_id,value=>{root.value=value});
const status=computed(()=>{
  const s=props.sync;
  if(s?.running) return "正在同步 Google Drive…";
  if(s?.last_error) return "同步失败："+s.last_error;
  if(s?.finished_at && !s.finished_at.startsWith("0001-")) return "同步完成："+s.resources+" 个资源，"+s.assets+" 个媒体文件";
  return "同步会扫描根目录下的子文件夹；每个子文件夹会成为一个资源，文件夹内图片和视频归为一组。新发现的资源默认不公开。";
});
function disconnect(){disconnectOpen.value=true}
function confirmDisconnect(){disconnectOpen.value=false;emit("disconnect")}
</script>
<template>
  <section class="admin-card">
    <h2>Google Drive 数据源</h2>
    <div class="admin-row">
      <span class="muted">连接状态：</span><strong>{{drive.connected?'已连接':'未连接'}}</strong>
      <a v-if="drive.configured && !busy && !sync?.running" class="btn btn-primary" href="/api/admin/drive/connect">{{drive.connected?'重新授权':'连接 Google Drive'}}</a>
      <button v-if="drive.connected" class="btn btn-danger" :disabled="busy || sync?.running" @click="disconnect">断开连接</button>
    </div>
    <div class="admin-status">{{drive.configured?'OAuth 客户端已配置。':'尚未配置 Google OAuth 客户端。'}} 云盘授权只保存在服务端。</div>
    <form class="admin-row" style="margin-top:13px" @submit.prevent="emit('save',root.trim())">
      <input v-model="root" aria-label="Google Drive 根文件夹 ID" placeholder="Google Drive 根文件夹 ID" minlength="5" maxlength="200" required :disabled="busy || sync?.running">
      <button class="btn" type="submit" :disabled="busy || sync?.running">保存文件夹</button>
      <button class="btn btn-primary" type="button" :disabled="busy || sync?.running || !drive.connected || !drive.root_folder_id || root.trim()!==drive.root_folder_id" @click="emit('sync')">{{sync?.running?'正在同步…':'开始同步'}}</button>
    </form>
    <div class="admin-status" role="status">{{status}}</div>
    <div v-if="pollError" class="notice error" role="alert">{{pollError}}</div>
    <AdminConfirmDialog v-model="disconnectOpen" title="断开 Google Drive？" description="断开后将停止访问 Google Drive，但已经同步的资源记录不会删除。" confirm-label="断开连接" tone="danger" @confirm="confirmDisconnect"/>
  </section>
</template>
