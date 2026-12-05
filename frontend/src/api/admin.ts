import { apiRequest } from "./client";
import type { CategoryNode, ResourceDetail, ResourcePage } from "../types/resource";
import type { DriveStatus, Performance, ResourceUpdate, SyncStatus } from "../types/admin";
const base = "/api/admin";
const post = <T>(path: string, payload: unknown, signal?: AbortSignal) =>
  apiRequest<T>(base + path, {method:"POST",body:JSON.stringify(payload),signal});
export const getSession = (signal?: AbortSignal) => apiRequest<{authenticated:boolean}>(base+"/me",{signal});
export const login = (password: string,signal?: AbortSignal) => post<{authenticated:boolean}>("/login",{password},signal);
export const logout = (signal?: AbortSignal) => post<{authenticated:boolean}>("/logout",{},signal);
export const getDrive = (signal?: AbortSignal) => apiRequest<DriveStatus>(base+"/drive/status",{signal});
export const disconnectDrive = (signal?: AbortSignal) => post<{connected:boolean;warning?:string}>("/drive/disconnect",{},signal);
export const saveRoot = (folder_id:string,signal?: AbortSignal) => post<{saved:boolean}>("/settings/root-folder",{folder_id},signal);
export const startSync = (signal?: AbortSignal) => post<{started:boolean}>("/sync",{},signal);
export const getSync = (signal?: AbortSignal) => apiRequest<SyncStatus>(base+"/sync/status",{signal});
export const getPerformance = (signal?: AbortSignal) => apiRequest<Performance>(base+"/performance",{signal});
export const getAdminResources = (q:string,offset:number,signal?:AbortSignal,filters:Record<string,string>={}) =>
  apiRequest<ResourcePage>(base+"/resources?"+new URLSearchParams({q,offset:String(offset),limit:"30",...filters}),{signal});
export const getAdminResource = (id:string,signal?:AbortSignal) =>
  apiRequest<ResourceDetail>(base+"/resources/"+encodeURIComponent(id),{signal,cache:"no-store"});
export const updateResource = (id:string,update:ResourceUpdate,signal?:AbortSignal) =>
  apiRequest<{updated:boolean;warning?:string}>(base+"/resources/"+encodeURIComponent(id),{method:"PATCH",body:JSON.stringify(update),signal});

export const getAdminCategories = (signal?:AbortSignal) => apiRequest<{items:{name:string;count:number}[]}>(base+"/categories",{signal});
export const batchResources = (ids:string[],update:{published?:boolean;featured?:boolean;category?:string;category_ids?:number[];category_mode?:'add'|'remove'|'replace'},signal?:AbortSignal) => apiRequest<{updated:number;warning?:string}>(base+"/resources/batch",{method:"PATCH",body:JSON.stringify({ids,...update}),signal});

export const renameCategory = (name:string,newName:string,signal?:AbortSignal) => apiRequest<{updated:number;category:string}>(base+"/categories/"+encodeURIComponent(name),{method:"PATCH",body:JSON.stringify({name:newName}),signal});

export type CategoryInput = {name:string;parent_id:number|null;sort_order:number;enabled:boolean};
export const getCategoryTree = (signal?:AbortSignal) => apiRequest<{items:CategoryNode[]}>(base+"/category-tree",{signal});
export const createCategory = (input:CategoryInput,signal?:AbortSignal) => post<{id:number}>("/category-tree",input,signal);
export const updateCategory = (id:number,input:CategoryInput,signal?:AbortSignal) => apiRequest<{updated:boolean}>(base+"/category-tree/"+id,{method:"PATCH",body:JSON.stringify(input),signal});
export const deleteCategory = (id:number,signal?:AbortSignal) => apiRequest<{deleted:boolean}>(base+"/category-tree/"+id,{method:"DELETE",signal});
