import type { ResourceCard } from "../types/resource";
export function formatCount(value: number): string {
  return value >= 10000 ? (value / 10000).toFixed(1) + "万" : value.toLocaleString("zh-CN");
}
export function formatSize(value: number): string {
  if (!value) return "大小未知";
  if (value >= 1024 ** 3) return (value / 1024 ** 3).toFixed(2) + " GB";
  if (value >= 1024 ** 2) return (value / 1024 ** 2).toFixed(1) + " MB";
  return (value / 1024).toFixed(0) + " KB";
}
export function assetKind(item: ResourceCard): string {
  return item.video_count > 0 && item.image_count > 0 ? "图文视频" : item.video_count > 0 ? "视频合集" : "图片合集";
}
