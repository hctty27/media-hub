import { createRouter, createWebHistory, type RouteRecordRaw } from "vue-router";
import PlaceholderPage from "../pages/PlaceholderPage.vue";

const routes: RouteRecordRaw[] = [
  {
    path: "/",
    name: "home",
    component: PlaceholderPage,
    props: {
      title: "发现",
      description: "精选图片、视频与视觉合集。发现值得观看和收藏的内容。",
    },
  },
  {
    path: "/videos",
    name: "videos",
    component: PlaceholderPage,
    props: {
      title: "视频资源",
      description: "从短片到长视频，发现值得观看的内容。",
    },
  },
  {
    path: "/photos",
    name: "photos",
    component: PlaceholderPage,
    props: {
      title: "图片资源",
      description: "用视觉探索世界，浏览摄影与图片合集。",
    },
  },
  {
    path: "/resources/:slug",
    name: "resource-detail",
    component: PlaceholderPage,
    props: {
      title: "资源详情",
      description: "资源详情页将在公开页面迁移阶段接入现有 API。",
    },
  },
  {
    path: "/admin",
    name: "admin",
    component: PlaceholderPage,
    props: {
      title: "管理后台",
      description: "管理员登录、Google Drive 授权和资源管理将在后台迁移阶段接入。",
    },
  },
  {
    path: "/admin/",
    redirect: "/admin",
  },
  {
    path: "/:pathMatch(.*)*",
    name: "not-found",
    component: PlaceholderPage,
    props: {
      title: "页面不存在",
      description: "请返回首页继续浏览。",
    },
  },
];

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
  scrollBehavior() {
    return { top: 0 };
  },
});
