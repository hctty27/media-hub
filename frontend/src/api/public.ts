import { apiRequest } from "./client";
import type { ResourceDetail, ResourceKind, ResourcePage, ResourceSort } from "../types/resource";

export async function getCategories(signal?: AbortSignal): Promise<string[]> {
  const data = await apiRequest<{ items: string[] }>("/api/public/categories", { signal });
  return data.items ?? [];
}
export function getResources(filters: { q?: string; category?: string; kind?: ResourceKind; sort?: ResourceSort; limit?: number; offset?: number } = {}, signal?: AbortSignal): Promise<ResourcePage> {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries({ limit: 24, offset: 0, ...filters })) {
    if (value !== undefined && value !== "") query.set(key, String(value));
  }
  return apiRequest<ResourcePage>("/api/public/resources?" + query.toString(), { signal });
}
export function getResource(slug: string, signal?: AbortSignal): Promise<ResourceDetail> {
  return apiRequest<ResourceDetail>("/api/public/resources/" + encodeURIComponent(slug), { signal });
}
