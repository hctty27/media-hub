<script setup lang="ts">
import { onMounted,onUnmounted,ref,computed } from "vue";
import { useRoute } from "vue-router";
import * as api from "../api/admin";
import { ApiError } from "../api/client";
import type { DriveStatus,Performance,ResourceUpdate,SyncStatus } from "../types/admin";
import type { ResourcePage } from "../types/resource";
import AdminLogin from "../components/admin/AdminLogin.vue";
import DrivePanel from "../components/admin/DrivePanel.vue";
import PerformancePanel from "../components/admin/PerformancePanel.vue";
import ResourceEditor from "../components/admin/ResourceEditor.vue";
import Pagination from "../components/Pagination.vue";

const route=useRoute();
const session=ref<"checking"|"anonymous"|"authenticated"|"error">("checking");
const loginBusy=ref(false);
const loginError=ref("");
const drive=ref<DriveStatus|null>(null);
const sync=ref<SyncStatus|null>(null);
const performance=ref<Performance|null>(null);
const resources=ref<ResourcePage|null>(null);
const query=ref("");
const applied=ref("");
const offset=ref(0);
const pageBusy=ref(false);
const driveBusy=ref(false);
const perfBusy=ref(false);
const logoutBusy=ref(false);
const busyIds=ref(new Set<string>());
const notice=ref("");
const noticeError=ref(false);
const pageError=ref("");
const driveError=ref("");
const perfError=ref("");
const pollError=ref("");
const ready=computed(()=>session.value==="authenticated");
let scope=new AbortController();
let disposed=false;
let pollTimer:ReturnType<typeof setTimeout>|undefined;
let listRequest:AbortController|undefined;
function stopPoll(){if(pollTimer!==undefined)clearTimeout(pollTimer);pollTimer=undefined}
function resetSession(){
  stopPoll();scope.abort();listRequest?.abort();
  scope=new AbortController();
  session.value="anonymous";drive.value=null;sync.value=null;performance.value=null;resources.value=null;
  busyIds.value=new Set();pageBusy.value=false;driveBusy.value=false;perfBusy.value=false;
  notice.value="";pageError.value="";driveError.value="";perfError.value="";pollError.value="";
  query.value="";applied.value="";offset.value=0;
}
function failure(e:unknown,signal:AbortSignal):string{
  if(disposed || signal.aborted)return "";
  if(e instanceof ApiError && e.status===401){
    resetSession();loginError.value="登录已失效，请重新登录。";return "";
  }
  return e instanceof Error?e.message:"请求失败";
}
function message(text:string,error=false){notice.value=text;noticeError.value=error}
async function loadList(){
  listRequest?.abort();
  const controller=new AbortController();listRequest=controller;
  pageBusy.value=true;pageError.value="";
  try{
    const result=await api.getAdminResources(applied.value,offset.value,controller.signal);
    if(controller.signal.aborted || disposed || !ready.value)return;
    if(result.total>0 && result.offset>=result.total){
      offset.value=Math.floor((result.total-1)/result.limit)*result.limit;
      void loadList();return;
    }
    resources.value=result;
  }catch(e){const m=failure(e,controller.signal);if(m)pageError.value=m}
  finally{if(listRequest===controller)pageBusy.value=false}
}
async function refreshPerformance(){
  if(perfBusy.value)return;
  const signal=scope.signal;perfBusy.value=true;perfError.value="";
  try{const data=await api.getPerformance(signal);if(!signal.aborted)performance.value=data}
  catch(e){const m=failure(e,signal);if(m)perfError.value=m}
  finally{if(!signal.aborted)perfBusy.value=false}
}
function schedulePoll(){
  stopPoll();
  if(!disposed && ready.value && sync.value?.running)pollTimer=setTimeout(()=>void poll(),2500);
}
async function poll(){
  const signal=scope.signal;
  if(signal.aborted||!ready.value)return;
  try{
    const previous=sync.value?.running;
    const next=await api.getSync(signal);
    if(signal.aborted)return;
    sync.value=next;pollError.value="";
    if(previous && !next.running){void loadList();void refreshPerformance()}
  }catch(e){const m=failure(e,signal);if(m)pollError.value="同步状态获取失败："+m}
  finally{if(!signal.aborted)schedulePoll()}
}
async function loadDrive(){
  const signal=scope.signal;
  driveError.value="";
  try{
    const [d,s]=await Promise.all([api.getDrive(signal),api.getSync(signal)]);
    if(signal.aborted)return;
    drive.value=d;sync.value=s;schedulePoll();
  }catch(e){const m=failure(e,signal);if(m)driveError.value=m}
}
async function enter(){
  session.value="authenticated";
  if(route.query.drive==="connected")message("Google Drive 授权成功。");
  if(route.query.drive==="error")message("Google Drive 授权失败或已取消。",true);
  await Promise.all([loadDrive(),loadList(),refreshPerformance()]);
}
async function check(){
  session.value="checking";loginError.value="";
  const signal=scope.signal;
  try{await api.getSession(signal);if(!signal.aborted)await enter()}
  catch(e){
    if(signal.aborted||disposed)return;
    if(e instanceof ApiError&&e.status===401){session.value="anonymous";return}
    session.value="error";loginError.value=e instanceof Error?e.message:"无法检查登录状态";
  }
}
async function login(password:string){
  if(loginBusy.value)return;
  loginBusy.value=true;loginError.value="";
  const signal=scope.signal;
  try{await api.login(password,signal);if(!signal.aborted)await enter()}
  catch(e){if(!signal.aborted)loginError.value=e instanceof Error?e.message:"登录失败"}
  finally{loginBusy.value=false}
}
async function logout(){
  if(logoutBusy.value)return;
  const signal=scope.signal;logoutBusy.value=true;
  try{await api.logout(signal);if(!signal.aborted){resetSession();loginError.value=""}}
  catch(e){const m=failure(e,signal);if(m)message(m,true)}
  finally{logoutBusy.value=false}
}
async function driveAction(action:()=>Promise<unknown>,success:string,onSuccess?:()=>void){
  if(driveBusy.value)return;
  const signal=scope.signal;driveBusy.value=true;
  try{const result=await action();if(!signal.aborted){onSuccess?.();const warning=typeof result==="object" && result!==null && "warning" in result && typeof result.warning==="string" ? result.warning : "";message(warning || success,!!warning)}}
  catch(e){const m=failure(e,signal);if(m)message(m,true)}
  finally{if(!signal.aborted)driveBusy.value=false}
}
function saveRoot(folder:string){
  void driveAction(()=>api.saveRoot(folder,scope.signal),"根文件夹 ID 已保存。",()=>{if(drive.value)drive.value={...drive.value,root_folder_id:folder}});
}
function disconnect(){
  void driveAction(()=>api.disconnectDrive(scope.signal),"已断开 Google Drive 授权。",()=>{if(drive.value)drive.value={...drive.value,connected:false}});
}
function start(){
  void driveAction(()=>api.startSync(scope.signal),"同步任务已启动。",()=>{sync.value={running:true,resources:0,assets:0};pollError.value="";schedulePoll()});
}
function search(){applied.value=query.value.trim();offset.value=0;void loadList()}
function changePage(value:number){offset.value=value;void loadList()}
async function save(id:string,update:ResourceUpdate){
  if(busyIds.value.has(id))return;
  const signal=scope.signal;busyIds.value.add(id);
  try{
    const result=await api.updateResource(id,update,signal);
    if(signal.aborted)return;
    if(resources.value)resources.value={...resources.value,items:resources.value.items.map(item=>item.id===id?{...item,...update}:item)};
    message(result.warning || "资源设置已保存。",!!result.warning);
    void loadList();
  }catch(e){const m=failure(e,signal);if(m)message(m,true)}
  finally{if(!signal.aborted)busyIds.value.delete(id)}
}
onMounted(check);
onUnmounted(()=>{disposed=true;stopPoll();scope.abort();listRequest?.abort()});
</script>
<template>
  <main v-if="session==='checking'" class="container"><div class="empty" role="status">正在检查登录状态…</div></main>
  <main v-else-if="session==='error'" class="container"><div class="notice error">{{loginError}} <button class="btn" @click="check">重试</button></div></main>
  <AdminLogin v-else-if="session==='anonymous'" :busy="loginBusy" :error="loginError" @login="login"/>
  <main v-else class="admin-wrap">
    <div class="admin-heading"><div><div class="eyebrow">CONTROL CENTER</div><h1>资源管理</h1><div class="muted">管理公开展示内容与 Google Drive 数据源</div></div><button class="btn" :disabled="logoutBusy" @click="logout">退出登录</button></div>
    <div v-if="notice" class="notice" :class="{error:noticeError}" :role="noticeError?'alert':'status'">{{notice}}</div>
    <DrivePanel v-if="drive" :drive="drive" :sync="sync" :busy="driveBusy" :poll-error="pollError" @save="saveRoot" @disconnect="disconnect" @sync="start"/>
    <section v-else class="admin-card"><h2>Google Drive 数据源</h2><div v-if="driveError" class="notice error">{{driveError}} <button class="btn" @click="loadDrive">重试</button></div><div v-else class="admin-status">正在加载…</div></section>
    <PerformancePanel :value="performance" :error="perfError" :busy="perfBusy" @refresh="refreshPerformance"/>
    <section class="admin-card">
      <div class="section-head"><div><h2 style="margin:0">资源目录</h2><div class="section-sub">{{resources?.total??0}} ITEMS · 仅发布内容对公众可见</div></div><form class="button-row" @submit.prevent="search"><input v-model="query" class="field" style="max-width:220px" placeholder="筛选资源…" aria-label="筛选资源"><button class="btn" :disabled="pageBusy || busyIds.size>0">搜索</button></form></div>
      <div v-if="pageError" class="notice error">{{pageError}} <button class="btn" @click="loadList">重试</button></div>
      <div v-if="pageBusy" class="admin-status" role="status">正在加载资源…</div>
      <div class="admin-list">
        <ResourceEditor v-for="item in resources?.items??[]" :key="item.id" :item="item" :busy="busyIds.has(item.id)" @save="save"/>
        <div v-if="!pageBusy && !pageError && !resources?.items.length" class="empty">暂无匹配资源。</div>
      </div>
      <fieldset v-if="resources" :disabled="pageBusy || busyIds.size>0" class="admin-pagination"><Pagination :total="resources.total" :limit="resources.limit" :offset="resources.offset" @change="changePage"/></fieldset>
    </section>
  </main>
</template>
