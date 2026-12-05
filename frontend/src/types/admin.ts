export interface DriveStatus {
  connected: boolean;
  configured: boolean;
  root_folder_id: string;
}
export interface SyncStatus {
  running: boolean;
  started_at?: string;
  finished_at?: string;
  last_error?: string;
  resources: number;
  assets: number;
}
export interface Performance {
  average_upstream_ms: number;
  upstream_requests: number;
  media_requests: number;
  active: number;
  bytes: number;
  errors: number;
  rate_limits: number;
  token_refreshes: number;
  cache_hits: number;
  cache_misses: number;
  cache_bytes: number;
}
export interface ResourceUpdate {
  title: string;
  description: string;
  category: string;
  category_ids?: number[];
  published: boolean;
  featured: boolean;
}
