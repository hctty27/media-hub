import { createRouter, createWebHistory, type RouteRecordRaw } from "vue-router";
const routes: RouteRecordRaw[] = [
  { path:"/", name:"home", component:()=>import("../pages/HomePage.vue") },
  { path:"/videos", name:"videos", component:()=>import("../pages/BrowsePage.vue") },
  { path:"/photos", name:"photos", component:()=>import("../pages/BrowsePage.vue") },
  { path:"/search", name:"search", component:()=>import("../pages/BrowsePage.vue") },
  { path:"/resources/:slug", name:"resource-detail", component:()=>import("../pages/ResourceDetailPage.vue") },
  { path:"/admin", name:"admin", component:()=>import("../pages/PlaceholderPage.vue"), props:{ title:"管理后台", description:"管理后台尚未迁移；正式网站继续使用现有管理后台。" } },
  { path:"/:pathMatch(.*)*", name:"not-found", component:()=>import("../pages/PlaceholderPage.vue"), props:{ title:"页面不存在", description:"请返回首页继续浏览。" } },
];
export const router = createRouter({
  history:createWebHistory(import.meta.env.BASE_URL),
  routes,
  scrollBehavior(_to,_from,savedPosition) { return savedPosition ?? {top:0}; },
});
