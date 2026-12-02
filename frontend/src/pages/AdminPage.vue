<script setup lang="ts">
import { onMounted,onUnmounted,ref,computed,watch,nextTick } from "vue";
import { useRoute,useRouter } from "vue-router";
import * as api from "../api/admin";
import { ApiError } from "../api/client";
import type { DriveStatus,Performance,ResourceUpdate,SyncStatus } from "../types/admin";
import type { ResourceCard,ResourcePage } from "../types/resource";
import AdminLogin from "../components/admin/AdminLogin.vue";
import AdminIcon from "../components/admin/AdminIcon.vue";
import AdminSkeleton from "../components/admin/AdminSkeleton.vue";
import AdminEmptyState from "../components/admin/AdminEmptyState.vue";
import AdminConfirmDialog from "../components/admin/AdminConfirmDialog.vue";
import DrivePanel from "../components/admin/DrivePanel.vue";
import PerformancePanel from "../components/admin/PerformancePanel.vue";
import ResourceEditor from "../components/admin/ResourceEditor.vue";
import Pagination from "../components/Pagination.vue";
import "../styles/admin.css";

const route=useRoute();
const router=useRouter();
const tabs=[{id:"overview",label:"总览",icon:"overview"},{id:"resources",label:"资源管理",icon:"resources"},{id:"categories",label:"分类管理",icon:"categories"},{id:"sync",label:"同步管理",icon:"sync"},{id:"drive",label:"数据源",icon:"drive"},{id:"performance",label:"性能监控",icon:"performance"}] as const;
const tab=computed(()=>tabs.find(t=>t.id===route.query.tab)?.id??"overview");
const tabTitle=computed(()=>tabs.find(t=>t.id===tab.value)?.label??"总览");
const view=ref<"table"|"grid">("table");
const compact=ref(false);
const mobileNavOpen=ref(false);
let layoutQuery:MediaQueryList|undefined;
function updateLayout(){compact.value=layoutQuery?.matches??false;if(!compact.value)mobileNavOpen.value=false}
watch(()=>route.fullPath,()=>{mobileNavOpen.value=false});
const theme=ref<"light"|"dark"|"system">("system");
try {
  if(localStorage.getItem("mediahub-admin-view")==="grid")view.value="grid";
  const saved=localStorage.getItem("mediahub-admin-theme");
  if(saved==="light"||saved==="dark")theme.value=saved;
}catch{}
watch(view,v=>{try{localStorage.setItem("mediahub-admin-view",v)}catch{}});
watch(theme,v=>{try{localStorage.setItem("mediahub-admin-theme",v)}catch{}});
const editing=ref<string|null>(null);
const editorError=ref("");
const editorMode=ref<"edit"|"preview">("edit");
const editor=ref<HTMLDialogElement|null>(null);
const editorItems=ref<ResourceCard[]>([]);
const editorDirty=ref(false);
const editorNeedsRefresh=ref(false);
const editorIndex=computed(()=>editorItems.value.findIndex(r=>r.id===editing.value));
const selected=computed(()=>editorItems.value[editorIndex.value]);
const editorBusy=computed(()=>!!editing.value&&busyIds.value.has(editing.value));
async function openEditor(item:ResourceCard,mode:"edit"|"preview"="edit"){
  editorItems.value=[...(resources.value?.items??[item])];
  if(!editorItems.value.some(r=>r.id===item.id))editorItems.value=[item];
  editorDirty.value=false;editorNeedsRefresh.value=false;
  editorMode.value=mode;editorError.value="";
  editing.value=item.id;
  await nextTick();
  if(editor.value&&!editor.value.open)editor.value.showModal();
}
function canLeaveEditor(){return !editorBusy.value&&(!editorDirty.value||window.confirm("尚有未保存的修改，确定放弃吗？"))}
function finishEditor(){
  editing.value=null;editorItems.value=[];editorDirty.value=false;
  if(editorNeedsRefresh.value){editorNeedsRefresh.value=false;if(ready.value){void loadList();void loadCategories()}}
}
function closeEditor(force=false){if(!force&&!canLeaveEditor())return;editor.value?.close();finishEditor()}
function onEditorClosed(){if(!editor.value?.open)finishEditor()}
async function moveEditor(step:number,force=false){
  const target=editorItems.value[editorIndex.value+step];
  if(!target||(!force&&!canLeaveEditor()))return;
  editorDirty.value=false;editorError.value="";editorMode.value="preview";editing.value=target.id;
  await nextTick();if(editor.value)editor.value.scrollTop=0;
}
watch(tab,()=>closeEditor(true));
watch(()=>route.query.category,value=>{if(ready.value&&typeof value==="string"&&tab.value==="resources"){categoryFilter.value=value;search()} });

const session=ref<"checking"|"anonymous"|"authenticated"|"error">("checking");
const loginBusy=ref(false);
const loginError=ref("");
const drive=ref<DriveStatus|null>(null);
const sync=ref<SyncStatus|null>(null);
const performance=ref<Performance|null>(null);
const resources=ref<ResourcePage|null>(null);
const query=ref("");
const statusFilter=ref("");
const categoryFilter=ref("");
const kindFilter=ref("");
const categories=ref<{name:string;count:number}[]>([]);
const categoriesError=ref("");
const renameDialogOpen=ref(false);
const renameSource=ref("");
const renameValue=ref("");
const renameBusy=ref(false);
const chosen=ref(new Set<string>());
const batchBusy=ref(false);
const batchCategory=ref("");
const batchIDs=ref<string[]>([]);
const batchDialogOpen=ref(false);
const batchAction=ref<"publish"|"unpublish"|"feature"|"unfeature"|"category">("publish");
const batchLabel=computed(()=>({publish:"发布",unpublish:"下架",feature:"设为精选",unfeature:"取消精选",category:"修改分类"}[batchAction.value]));
const allChosen=computed(()=>!!resources.value?.items.length&&resources.value.items.every(r=>chosen.value.has(r.id)));
function toggle(id:string){if(chosen.value.has(id))chosen.value.delete(id);else chosen.value.add(id)}
function toggleAll(){if(allChosen.value)chosen.value.clear();else for(const r of resources.value?.items??[])chosen.value.add(r.id)}
function askBatch(action:typeof batchAction.value){if(!chosen.value.size||batchBusy.value||pageBusy.value)return;batchIDs.value=[...chosen.value];batchAction.value=action;batchCategory.value="";batchDialogOpen.value=true}
function askRenameCategory(name:string){renameSource.value=name;renameValue.value=name;renameDialogOpen.value=true}
async function runRenameCategory(){
  const oldName=renameSource.value,newName=renameValue.value.trim();
  if(renameBusy.value||!oldName||!newName)return;
  const signal=scope.signal;renameBusy.value=true;renameDialogOpen.value=false;
  try{
    const result=await api.renameCategory(oldName,newName,signal);
    if(signal.aborted)return;
    if(categoryFilter.value===oldName)categoryFilter.value=newName;
    if(route.query.category===oldName)await router.replace({query:{...route.query,category:newName}});
    message("分类已重命名，更新了 "+result.updated+" 条资源。");
    await Promise.all([loadCategories(),loadList()]);
  }catch(e){const m=failure(e,signal);if(m)message(m,true)}
  finally{if(!signal.aborted)renameBusy.value=false}
}
async function loadCategories(){
  const signal=scope.signal;categoriesError.value="";
  try{const result=await api.getAdminCategories(signal);if(!signal.aborted)categories.value=result.items}
  catch(e){const m=failure(e,signal);if(m)categoriesError.value=m}
}
async function runBatch(){
  if(batchBusy.value||!batchIDs.value.length)return;
  const action=batchAction.value;
  const update=action==="category"?{category:batchCategory.value.trim()}:action==="publish"?{published:true}:action==="unpublish"?{published:false}:action==="feature"?{featured:true}:{featured:false};
  if(action==="category"&&!batchCategory.value.trim())return;
  batchBusy.value=true;const signal=scope.signal;
  batchDialogOpen.value=false;
  try{
    const result=await api.batchResources([...batchIDs.value],update,signal);
    if(signal.aborted)return;
    chosen.value.clear();batchIDs.value=[];message(result.warning || "已更新 "+result.updated+" 条资源。",!!result.warning);
    await Promise.all([loadList(),loadCategories()]);
  }catch(e){const m=failure(e,signal);if(m)message(m,true)}
  finally{if(!signal.aborted)batchBusy.value=false}
}
function selectStatus(value:string){if(statusFilter.value===value)return;statusFilter.value=value;search()}
function resetFilters(){statusFilter.value="";categoryFilter.value="";kindFilter.value="";query.value="";search()}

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
  editorNeedsRefresh.value=false;closeEditor(true);stopPoll();scope.abort();listRequest?.abort();
  scope=new AbortController();
  session.value="anonymous";drive.value=null;sync.value=null;performance.value=null;resources.value=null;
  busyIds.value=new Set();pageBusy.value=false;driveBusy.value=false;perfBusy.value=false;
  notice.value="";pageError.value="";driveError.value="";perfError.value="";pollError.value="";
  query.value="";applied.value="";offset.value=0;
  statusFilter.value="";categoryFilter.value="";kindFilter.value="";categories.value=[];categoriesError.value="";chosen.value.clear();batchIDs.value=[];batchBusy.value=false;batchDialogOpen.value=false;renameDialogOpen.value=false;renameBusy.value=false;renameSource.value="";renameValue.value="";
}
function expireSession(){resetSession();loginError.value="登录已失效，请重新登录。"}
function failure(e:unknown,signal:AbortSignal):string{
  if(disposed || signal.aborted)return "";
  if(e instanceof ApiError && e.status===401){
    expireSession();return "";
  }
  return e instanceof Error?e.message:"请求失败";
}
function message(text:string,error=false){notice.value=text;noticeError.value=error}
async function loadList(){
  listRequest?.abort();
  const controller=new AbortController();listRequest=controller;
  pageBusy.value=true;pageError.value="";chosen.value.clear();
  try{
    const result=await api.getAdminResources(applied.value,offset.value,controller.signal,{status:statusFilter.value,category:categoryFilter.value,kind:kindFilter.value});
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
    if(previous && !next.running){void loadList();void refreshPerformance();void loadCategories()}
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
  if(typeof route.query.category==="string")categoryFilter.value=route.query.category;
  if(route.query.drive==="connected")message("Google Drive 授权成功。");
  if(route.query.drive==="error")message("Google Drive 授权失败或已取消。",true);
  await Promise.all([loadDrive(),loadList(),refreshPerformance(),loadCategories()]);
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
async function save(id:string,update:ResourceUpdate,advance=false){
  if(busyIds.value.has(id))return;
  editorError.value="";
  const signal=scope.signal;busyIds.value.add(id);
  try{
    const result=await api.updateResource(id,update,signal);
    if(signal.aborted)return;
    if(resources.value)resources.value={...resources.value,items:resources.value.items.map(item=>item.id===id?{...item,...update}:item)};
    message(result.warning || "资源设置已保存。",!!result.warning);
    editorItems.value=editorItems.value.map(item=>item.id===id?{...item,...update}:item);
    editorDirty.value=false;editorNeedsRefresh.value=true;
    if(advance&&editorIndex.value+1<editorItems.value.length){await moveEditor(1,true)}else{closeEditor(true)}
  }catch(e){const m=failure(e,signal);if(m){editorError.value=m;message(m,true)}}
  finally{if(!signal.aborted)busyIds.value.delete(id)}
}
onMounted(()=>{layoutQuery=window.matchMedia("(max-width:1000px)");updateLayout();layoutQuery.addEventListener("change",updateLayout);void check()});
onUnmounted(()=>{layoutQuery?.removeEventListener("change",updateLayout);disposed=true;stopPoll();scope.abort();listRequest?.abort()});
</script>
<template>
  <div class="admin-v2" :data-theme="theme">
    <main v-if="session==='checking'" class="admin-login-screen"><AdminSkeleton variant="panel"/></main>
    <main v-else-if="session==='error'" class="admin-login-screen"><div class="notice error">{{loginError}} <button class="btn" @click="check">重试</button></div></main>
    <div v-else-if="session==='anonymous'" class="admin-login-screen"><AdminLogin :busy="loginBusy" :error="loginError" @login="login"/><RouterLink to="/" class="admin-back">← 返回公开网站</RouterLink></div>
    <div v-else class="admin-workspace">
      <aside class="admin-sidebar" :class="{'is-menu-open':mobileNavOpen}">
        <div class="admin-sidebar-head"><RouterLink :to="{name:'admin'}" class="admin-brand" @click="mobileNavOpen=false"><img class="admin-brand-logo" src="/mp-symbol-transparent.webp" alt="MP Adult Media"></RouterLink><button v-if="compact" type="button" class="btn admin-menu-toggle" :aria-expanded="mobileNavOpen" aria-controls="admin-navigation" @click="mobileNavOpen=!mobileNavOpen"><AdminIcon :name="mobileNavOpen?'close':'list'" :size="20"/>{{mobileNavOpen?'收起':'菜单'}}</button></div>
        <nav id="admin-navigation" aria-label="管理导航" class="admin-nav">
          <RouterLink v-for="item in tabs" :key="item.id" :to="{name:'admin',query:{tab:item.id}}" :class="{active:tab===item.id}" :aria-current="tab===item.id?'page':undefined" @click="mobileNavOpen=false"><AdminIcon :name="item.icon" :size="18"/>{{item.label}}</RouterLink>
        </nav>
        <div class="admin-sidebar-bottom"><RouterLink to="/" class="admin-back"><AdminIcon name="external" :size="15"/> 公开网站</RouterLink><button class="btn" :disabled="logoutBusy" @click="logout"><AdminIcon name="logout" :size="15"/>退出登录</button></div>
      </aside>
      <div class="admin-workarea">
        <header class="admin-topline"><span>管理工作台 <span class="muted">/</span> {{tabTitle}}</span><div class="admin-top-actions"><span class="admin-connection" :class="{connected:drive?.connected}">{{drive?.connected?'Drive 已连接':drive?'Drive 未连接':'Drive 状态待加载'}}</span><select v-model="theme" aria-label="外观主题"><option value="system">跟随系统</option><option value="light">浅色</option><option value="dark">深色</option></select></div></header>
        <main class="admin-content">
          <div class="admin-heading"><div><h1>{{tabTitle}}</h1><p class="muted">{{tab==='overview'?'管理媒体资源、数据源和系统状态':tab==='resources'?'浏览、编辑和发布媒体资源':tab==='categories'?'查看全库分类与资源数量':tab==='sync'?'查看最近同步任务状态':tab==='drive'?'管理 Google Drive 授权和同步目录':'查看本进程传输与缓存指标'}}</p></div><RouterLink v-if="tab==='overview'" class="btn btn-primary" :to="{name:'admin',query:{tab:'resources'}}">管理资源 →</RouterLink></div>
          <div v-if="notice" class="notice" :class="{error:noticeError}" :role="noticeError?'alert':'status'">{{notice}} <button class="admin-dismiss" aria-label="关闭通知" @click="notice=''">×</button></div>
          <template v-if="tab==='overview'">
            <AdminSkeleton v-if="pageBusy&&!resources" variant="metrics" :count="4"/>
            <div v-else class="admin-metrics">
              <div class="admin-metric"><span>资源总量</span><strong>{{resources?.total??'—'}}</strong><small>全部资源目录</small></div>
              <div class="admin-metric"><span>Google Drive</span><strong>{{drive?(drive.connected?'已连接':'未连接'):'—'}}</strong><small>数据源状态</small></div>
              <div class="admin-metric"><span>同步状态</span><strong>{{sync?(sync.running?'同步中':sync.last_error?'失败':sync.finished_at&&!sync.finished_at.startsWith('0001-')?'已完成':'未运行'):'—'}}</strong><small>最近一次任务</small></div>
              <div class="admin-metric"><span>回源响应头延迟</span><strong>{{performance?performance.average_upstream_ms+' ms':'—'}}</strong><small>进程启动后平均值</small></div>
            </div>
            <section class="admin-card admin-recent-card">
              <div class="section-head"><div><h2>最近更新</h2><p class="muted">按最近修改时间排列</p></div><RouterLink class="admin-inline-link" :to="{name:'admin',query:{tab:'resources'}}">全部资源 <AdminIcon name="chevron" :size="15"/></RouterLink></div>
              <AdminSkeleton v-if="pageBusy&&!resources" variant="rows" :count="3"/>
              <div v-else-if="resources?.items.length" class="admin-recent-list">
                <button v-for="item in resources.items.slice(0,5)" :key="item.id" class="admin-recent-row" @click="openEditor(item,'preview')">
                  <img v-if="item.cover_url" :src="item.cover_url" loading="lazy" decoding="async" alt="" class="admin-thumb">
                  <span v-else class="admin-thumb admin-recent-placeholder"><AdminIcon name="image" :size="19"/></span>
                  <span class="admin-recent-copy"><strong>{{item.title}}</strong><small>{{item.category}} · {{item.asset_count}} 个文件 · {{item.views}} 次浏览</small></span>
                  <span class="admin-state" :class="{published:item.published}">{{item.published?'已发布':'未发布'}}</span>
                  <AdminIcon name="edit" :size="16"/>
                </button>
              </div>
              <AdminEmptyState v-else title="还没有资源" description="连接 Google Drive 并完成首次同步后，资源会显示在这里。" icon="resources"/>
            </section>
            <section class="admin-card"><h2>快捷操作</h2><div class="admin-shortcuts"><RouterLink v-for="item in tabs.slice(1)" :key="item.id" :to="{name:'admin',query:{tab:item.id}}"><AdminIcon :name="item.icon" :size="18"/><strong>{{item.label}}</strong><AdminIcon name="chevron" :size="16"/></RouterLink></div></section>
            <PerformancePanel :value="performance" :error="perfError" :busy="perfBusy" @refresh="refreshPerformance"/>
          </template>
          <template v-else-if="tab==='categories'"><section class="admin-card"><div class="section-head"><div><h2>资源分类</h2><p class="muted">按分类查看资源数量，也可以重命名整个分类。</p></div><button class="btn" :disabled="renameBusy" @click="loadCategories"><AdminIcon name="refresh" :size="15"/>刷新</button></div><div v-if="categoriesError" class="notice error">{{categoriesError}}</div><div class="admin-category-list"><div v-for="item in categories" :key="item.name" class="admin-category-row"><RouterLink class="admin-category-link" :to="{name:'admin',query:{tab:'resources',category:item.name}}"><span class="admin-category-symbol"><AdminIcon name="categories" :size="18"/></span><span><strong>{{item.name}}</strong><small>{{item.count}} 条资源</small></span><AdminIcon name="chevron" :size="16"/></RouterLink><button class="btn" :disabled="renameBusy" @click="askRenameCategory(item.name)"><AdminIcon name="edit" :size="15"/>重命名</button></div></div><AdminEmptyState v-if="!categories.length&&!categoriesError" title="还没有资源分类" description="编辑资源或批量修改分类后，这里会自动汇总分类。" icon="categories"/></section></template>
          <template v-else-if="tab==='drive'">
            <DrivePanel v-if="drive" :drive="drive" :sync="sync" :busy="driveBusy" :poll-error="pollError" @save="saveRoot" @disconnect="disconnect" @sync="start"/>
            <section v-else class="admin-card"><h2>Google Drive 数据源</h2><div v-if="driveError" class="notice error">{{driveError}} <button class="btn" @click="loadDrive">重试</button></div><div v-else class="admin-status">正在加载…</div></section>
          </template>
          <template v-else-if="tab==='sync'">
            <section class="admin-card"><div class="section-head"><h2>最近同步任务</h2><button class="btn btn-primary" :disabled="driveBusy||!drive?.connected||!drive.root_folder_id||sync?.running" @click="start">{{sync?.running?'同步中…':'开始同步'}}</button></div>
              <div class="admin-metrics"><div class="admin-metric"><span>任务状态</span><strong>{{sync?(sync.running?'运行中':sync.last_error?'失败':sync.finished_at&&!sync.finished_at.startsWith('0001-')?'完成':'未运行'):'—'}}</strong></div><div class="admin-metric"><span>资源</span><strong>{{sync?.resources??'—'}}</strong></div><div class="admin-metric"><span>媒体文件</span><strong>{{sync?.assets??'—'}}</strong></div></div>
              <p v-if="sync?.last_error" class="notice error">{{sync.last_error}}</p><p v-if="pollError||driveError" class="notice error">{{pollError||driveError}}</p><p v-if="!drive?.connected||!drive.root_folder_id" class="muted">请先在数据源页面连接并配置 Google Drive。</p><button class="btn" :disabled="driveBusy||sync?.running" @click="loadDrive">刷新状态</button>
            </section>
          </template>
          <PerformancePanel v-else-if="tab==='performance'" :value="performance" :error="perfError" :busy="perfBusy" @refresh="refreshPerformance"/>
          <section v-else class="admin-card admin-library">
            <div class="admin-library-toolbar"><form class="admin-search" @submit.prevent="search"><input v-model="query" class="field" placeholder="搜索资源名称…" aria-label="搜索资源"><button class="btn" :disabled="pageBusy||batchBusy||busyIds.size>0">搜索</button></form><div class="admin-view-switch" role="group" aria-label="资源视图"><button :aria-pressed="view==='table'" aria-label="列表视图" @click="view='table'"><AdminIcon name="list" :size="16"/>列表</button><button :aria-pressed="view==='grid'" aria-label="网格视图" @click="view='grid'"><AdminIcon name="grid" :size="16"/>网格</button></div></div>
            <div class="admin-status-tabs" role="group" aria-label="发布状态"><button v-for="filter in [{value:'',label:'全部'},{value:'unpublished',label:'未发布'},{value:'published',label:'已发布'},{value:'featured',label:'精选'}]" :key="filter.value" type="button" class="btn" :aria-pressed="statusFilter===filter.value" :disabled="pageBusy||batchBusy" @click="selectStatus(filter.value)">{{filter.label}}</button></div><div class="admin-filters"><select v-model="categoryFilter" aria-label="分类" :disabled="pageBusy||batchBusy" @change="search"><option value="">全部分类</option><option v-if="categoryFilter&&!categories.some(c=>c.name===categoryFilter)" :value="categoryFilter">{{categoryFilter}}</option><option v-for="c in categories" :key="c.name" :value="c.name">{{c.name}} ({{c.count}})</option></select><select v-model="kindFilter" aria-label="媒体类型" :disabled="pageBusy||batchBusy" @change="search"><option value="">全部类型</option><option value="image">包含图片</option><option value="video">包含视频</option></select><button class="btn" :disabled="pageBusy||batchBusy" @click="resetFilters">清除筛选</button></div>
            <div v-if="chosen.size" class="admin-batchbar admin-batch-compact" role="group" aria-label="批量操作"><div class="admin-batch-summary"><strong>已选 {{chosen.size}} 条（当前页）</strong><button type="button" class="btn" @click="chosen.clear()" :disabled="batchBusy">取消选择</button></div><div class="admin-batch-actions"><button type="button" class="btn btn-primary" :disabled="batchBusy||pageBusy" @click="askBatch('publish')">发布</button><button type="button" class="btn" :disabled="batchBusy||pageBusy" @click="askBatch('unpublish')">下架</button><button type="button" class="btn" :disabled="batchBusy||pageBusy" @click="askBatch('category')">分类</button><select aria-label="其他批量操作" :disabled="batchBusy||pageBusy" value="" @change="(event)=>{const select=event.target as HTMLSelectElement;const action=select.value;if(action==='feature'||action==='unfeature')askBatch(action);select.value=''}"><option value="">更多</option><option value="feature">设为精选</option><option value="unfeature">取消精选</option></select></div></div>
            <p v-if="categoriesError" class="muted">{{categoriesError}}</p><p class="muted admin-count">共 {{resources?.total??0}} 条资源 · 仅已发布内容对公众可见</p>
            <div v-if="pageError" class="notice error">{{pageError}} <button class="btn" @click="loadList">重试</button></div>
            <AdminSkeleton v-if="pageBusy" variant="rows" :count="5"/>
            <div v-if="view==='table' && !compact && resources?.items.length" class="admin-table-scroll"><table class="admin-table"><thead><tr><th><input type="checkbox" aria-label="选择当前页全部资源" :checked="allChosen" :disabled="pageBusy||batchBusy" @change="toggleAll"></th><th>资源名称</th><th>分类</th><th>文件</th><th>发布状态</th><th>浏览量</th><th>操作</th></tr></thead><tbody><tr v-for="item in resources.items" :key="item.id"><td><input type="checkbox" :aria-label="'选择 '+item.title" :checked="chosen.has(item.id)" :disabled="pageBusy||batchBusy" @change="toggle(item.id)"></td><td><button class="admin-item-name" @click="openEditor(item,'preview')"><img v-if="item.cover_url" :src="item.cover_url" loading="lazy" decoding="async" alt="" class="admin-thumb"><span v-else class="admin-thumb"></span><span>{{item.title}}</span></button></td><td>{{item.category}}</td><td>{{item.asset_count}}</td><td><span class="admin-state" :class="{published:item.published}">{{item.published?'已发布':'未发布'}}</span><span v-if="item.featured" class="admin-featured">精选</span></td><td>{{item.views}}</td><td><div class="admin-row-actions"><button class="btn" @click="openEditor(item,'preview')">预览</button><button class="btn" @click="openEditor(item)">编辑</button></div></td></tr></tbody></table></div>
            <div v-else-if="view==='table' && compact && resources?.items.length" class="admin-mobile-library">
              <label class="admin-select-all"><input type="checkbox" :checked="allChosen" :disabled="pageBusy||batchBusy" @change="toggleAll">选择当前页全部资源</label>
              <article v-for="item in resources.items" :key="item.id" class="admin-mobile-resource">
                <div class="admin-mobile-resource-main"><button type="button" class="admin-mobile-cover" :aria-label="'预览 '+item.title" @click="openEditor(item,'preview')"><img v-if="item.cover_url" :src="item.cover_url" loading="lazy" decoding="async" alt=""><AdminIcon v-else name="image" :size="24"/></button><div class="admin-mobile-resource-info"><strong>{{item.title}}</strong><span>{{item.category}} · {{item.asset_count}} 文件</span><span>{{item.image_count}} 图片 · {{item.video_count}} 视频 · {{item.views}} 浏览</span><div><span class="admin-state" :class="{published:item.published}">{{item.published?'已发布':'未发布'}}</span><span v-if="item.featured" class="admin-featured">精选</span></div></div></div>
                <div class="admin-mobile-resource-actions"><label class="checkline"><input type="checkbox" :checked="chosen.has(item.id)" :disabled="pageBusy||batchBusy" @change="toggle(item.id)">选择</label><div class="admin-row-actions"><button type="button" class="btn" @click="openEditor(item,'preview')">预览</button><button type="button" class="btn" @click="openEditor(item)"><AdminIcon name="edit" :size="16"/>编辑</button></div></div>
              </article>
            </div>
            <div v-else-if="view==='grid'" class="admin-gallery"><label v-if="resources?.items.length" class="admin-select-all"><input type="checkbox" :checked="allChosen" :disabled="pageBusy||batchBusy" @change="toggleAll">选择当前页全部资源</label><article v-for="item in resources?.items??[]" :key="item.id" class="admin-gallery-item"><button class="admin-gallery-cover" @click="openEditor(item,'preview')"><img v-if="item.cover_url" :src="item.cover_url" loading="lazy" decoding="async" alt=""><span v-else>暂无封面</span></button><div class="admin-gallery-info"><label class="checkline"><input type="checkbox" :checked="chosen.has(item.id)" :disabled="pageBusy||batchBusy" @change="toggle(item.id)">选择资源</label><strong>{{item.title}}</strong><small>{{item.category}} · {{item.asset_count}} 个文件</small><div><span class="admin-state" :class="{published:item.published}">{{item.published?'已发布':'未发布'}}</span><div class="admin-row-actions"><button class="btn" @click="openEditor(item,'preview')">预览</button><button class="btn" @click="openEditor(item)">编辑</button></div></div></div></article></div>
            <AdminEmptyState v-if="!pageBusy&&!pageError&&!resources?.items.length" title="没有找到资源" description="试试调整搜索关键词或清除筛选条件。" icon="search"/>
            <fieldset v-if="resources" :disabled="pageBusy||batchBusy||busyIds.size>0" class="admin-pagination"><Pagination :total="resources.total" :limit="resources.limit" :offset="resources.offset" @change="changePage"/></fieldset>
          </section>
        </main>
      </div>
      <nav v-if="compact" class="admin-bottom-nav" aria-label="移动端快捷导航"><RouterLink v-for="item in tabs.slice(0,4)" :key="item.id" :to="{name:'admin',query:{tab:item.id}}" :aria-current="tab===item.id?'page':undefined"><AdminIcon :name="item.icon" :size="21"/><span>{{item.label}}</span></RouterLink><button type="button" :aria-expanded="mobileNavOpen" aria-controls="admin-navigation" @click="mobileNavOpen=!mobileNavOpen"><AdminIcon name="list" :size="21"/><span>更多</span></button></nav>
      <AdminConfirmDialog v-model="renameDialogOpen" title="重命名分类" description="这会将所有属于该分类的资源一起移动到新名称；如果目标分类已存在，两类资源会合并。" confirm-label="保存分类名称" :busy="renameBusy" @confirm="runRenameCategory"><label class="admin-dialog-label" for="rename-category">新分类名称</label><input id="rename-category" v-model="renameValue" maxlength="48" placeholder="输入新分类名称" required></AdminConfirmDialog>
      <AdminConfirmDialog v-model="batchDialogOpen" :title="'批量'+batchLabel" :description="'确认对已选中的 '+batchIDs.length+' 条资源执行'+batchLabel+'？'+(batchAction==='publish'?'发布后公众将可访问这些媒体。':'')" :confirm-label="'确认'+batchLabel" :busy="batchBusy" :tone="batchAction==='publish'||batchAction==='unpublish'?'danger':'default'" @confirm="runBatch"><template v-if="batchAction==='category'"><label class="admin-dialog-label" for="batch-category">选择已有分类或输入新分类</label><input id="batch-category" v-model="batchCategory" placeholder="输入分类名称" maxlength="48" list="batch-category-options" required><datalist id="batch-category-options"><option v-for="c in categories" :key="c.name" :value="c.name"/></datalist><div class="admin-category-chips"><button v-for="c in [...categories].sort((a,b)=>b.count-a.count).slice(0,6)" :key="c.name" class="btn" type="button" :aria-pressed="batchCategory===c.name" @click="batchCategory=c.name">{{c.name}}</button></div></template></AdminConfirmDialog>
      <dialog ref="editor" class="admin-drawer" @close="onEditorClosed" @cancel.prevent="closeEditor()"><div v-if="selected"><div class="admin-drawer-head"><h2>资源工作台</h2><button class="btn" aria-label="关闭编辑" :disabled="editorBusy" @click="closeEditor()">×</button></div><nav class="admin-resource-navigation" aria-label="当前页资源切换"><button type="button" class="btn" :disabled="editorBusy||editorIndex<=0" @click="moveEditor(-1)">上一条</button><span class="muted">当前页 {{editorIndex+1}} / {{editorItems.length}}</span><button type="button" class="btn" :disabled="editorBusy||editorIndex>=editorItems.length-1" @click="moveEditor(1)">下一条</button></nav><div v-if="editorError" class="notice error" role="alert">{{editorError}}</div><ResourceEditor :key="selected.id" :item="selected" :busy="busyIds.has(selected.id)" :initial-mode="editorMode" :categories="categories" :can-advance="editorIndex<editorItems.length-1" expanded @dirty-change="editorDirty=$event" @session-expired="expireSession" @save="save"/></div></dialog>
    </div>
  </div>
</template>
