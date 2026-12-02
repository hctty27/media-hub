import { createRouter,createWebHistory,type RouteRecordRaw } from "vue-router";
const routes:RouteRecordRaw[]=[
  {path:"/",name:"home",component:()=>import("../pages/HomePage.vue")},
  // Legacy bookmarks resolve to the unified catalog, not separate media pages.
  {path:"/videos",redirect:to=>({name:"search",query:to.query,hash:to.hash})},
  {path:"/photos",redirect:to=>({name:"search",query:to.query,hash:to.hash})},
  {path:"/search",name:"search",component:()=>import("../pages/BrowsePage.vue")},
  {path:"/resources/:slug",name:"resource-detail",component:()=>import("../pages/ResourceDetailPage.vue")},
  {path:"/age-check",name:"age-check",component:()=>import("../pages/AgeGatePage.vue")},
  {path:"/admin",name:"admin",component:()=>import("../pages/AdminPage.vue")},
  {path:"/:pathMatch(.*)*",name:"not-found",component:()=>import("../pages/PlaceholderPage.vue"),props:{title:"页面不存在",description:"请返回首页继续浏览。"}},
];
export const router=createRouter({
  history:createWebHistory(import.meta.env.BASE_URL),
  routes,
  scrollBehavior(_to,_from,savedPosition){return savedPosition??{top:0};},
});
router.beforeEach(to=>{
  if(to.name==="age-check"||to.name==="admin")return true;
  try{if(window.sessionStorage.getItem("frame-age-confirmed")==="yes")return true}catch{/* Fail closed if session storage is unavailable. */}
  return {name:"age-check",query:{redirect:to.fullPath}};
});
router.afterEach(to=>{
  const titles:Record<string,string>={
    home:"FRAME — 私人媒体档案",
    search:"搜索内容 — FRAME",admin:"管理后台 — FRAME","age-check":"年龄访问确认 — FRAME",
    "resource-detail":"媒体合集 — FRAME","not-found":"页面不存在 — FRAME",
  };
  if(to.name!=="resource-detail")document.title=titles[String(to.name)]??titles.home!;
  const description="FRAME 私人媒体档案。按分类发现、浏览和管理媒体合集。仅限达到当地法定成年年龄的用户访问。";
  document.querySelector('meta[name="description"]')?.setAttribute("content",description);
  document.querySelector('meta[property="og:title"]')?.setAttribute("content",document.title);
  document.querySelector('meta[property="og:description"]')?.setAttribute("content",description);
});
