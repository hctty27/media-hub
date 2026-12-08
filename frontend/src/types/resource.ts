export interface CategoryNode {
  id: number;
  parent_id: number | null;
  level: 1 | 2;
  name: string;
  sort_order: number;
  enabled: boolean;
  count: number;
}
export interface ResourceCard {
  id: string;
  slug: string;
  title: string;
  description: string;
  category: string;
  category_ids?: number[];
  category_names?: string[];
  featured: boolean;
  published?: boolean;
  views: number;
  created_at: string;
  cover_url?: string;
  asset_count: number;
  image_count: number;
  video_count: number;
}
export interface MediaAsset {
  id: string;
  name: string;
  mime_type: string;
  size_bytes: number;
  width: number;
  height: number;
  duration_ms: number;
  thumbnail_url?: string;
  content_url: string;
}
export interface ResourceDetail extends ResourceCard {
  assets: MediaAsset[];
  tags: string[];
}
export interface ResourcePage {
  items: ResourceCard[];
  total: number;
  limit: number;
  offset: number;
}
export type ResourceKind = "image" | "video";
export type ResourceSort = "new" | "popular" | "oldest" | "title";
