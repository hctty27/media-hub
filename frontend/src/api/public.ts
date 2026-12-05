import { apiRequest } from "./client";
import type { CategoryNode, ResourceDetail, ResourceKind, ResourcePage, ResourceSort } from "../types/resource";

export async function getCategories(signal?: AbortSignal): Promise<string[]> {
  const data = await apiRequest<{ items: string[] }>("/api/public/categories", { signal });
  return data.items ?? [];
}
export function getResources(filters: { q?: string; category?: string; category_id?: string|number; kind?: ResourceKind; featured?: boolean; sort?: ResourceSort; limit?: number; offset?: number } = {}, signal?: AbortSignal): Promise<ResourcePage> {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries({ limit: 24, offset: 0, ...filters })) {
    if (value !== undefined && value !== "" && value !== false) query.set(key, String(value));
  }
  return apiRequest<ResourcePage>("/api/public/resources?" + query.toString(), { signal });
}
export function getResource(slug: string, signal?: AbortSignal): Promise<ResourceDetail> {
  return apiRequest<ResourceDetail>("/api/public/resources/" + encodeURIComponent(slug), { signal });
}

export async function getCategoryTree(signal?:AbortSignal):Promise<CategoryNode[]> {
  const data=await apiRequest<{items:CategoryNode[]}>("/api/public/category-tree",{signal});
  return data.items??[];
}
