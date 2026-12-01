import { createRouter, createWebHistory, type RouteRecordRaw } from "vue-router";
const routes: RouteRecordRaw[] = [
  { path:"/", name:"home", component:()=>import("../pages/HomePage.vue") },
  { path:"/videos", name:"videos", component:()=>import("../pages/BrowsePage.vue") },
  { path:"/photos", name:"photos", component:()=>import("../pages/BrowsePage.vue") },
  { path:"/search", name:"search", component:()=>import("../pages/BrowsePage.vue") },
  { path:"/resources/:slug", name:"resource-detail", component:()=>import("../pages/ResourceDetailPage.vue") },
  { path:"/admin", name:"admin", component:()=>import("../pages/AdminPage.vue") },
  { path:"/:pathMatch(.*)*", name:"not-found", component:()=>import("../pages/PlaceholderPage.vue"), props:{ title:"页面不存在", description:"请返回首页继续浏览。" } },
];
export const router = createRouter({
  history:createWebHistory(import.meta.env.BASE_URL),
  routes,
  scrollBehavior(_to,_from,savedPosition) { return savedPosition ?? {top:0}; },
});

router.afterEach((to) => {
  if (to.name === "resource-detail") return;
  const titles: Record<string, string> = {home:"FRAME — A place for visual discovery",videos:"视频资源 — FRAME",photos:"图片资源 — FRAME",search:"搜索 — FRAME",admin:"管理后台 — FRAME","not-found":"页面不存在 — FRAME"};
  document.title = titles[String(to.name)] ?? titles.home!;
  const description = "精选图片、视频与视觉合集。发现值得观看和收藏的内容。";
  document.querySelector('meta[name="description"]')?.setAttribute("content",description);
  document.querySelector('meta[property="og:title"]')?.setAttribute("content",document.title);
  document.querySelector('meta[property="og:description"]')?.setAttribute("content",description);
});
