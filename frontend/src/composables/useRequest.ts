import { ref, shallowRef, onScopeDispose } from "vue";

export function useRequest<T>(loader: (signal: AbortSignal) => Promise<T>) {
  const data = shallowRef<T | null>(null);
  const loading = ref(false);
  const error = ref("");
  let current: AbortController | undefined;
  async function reload() {
    current?.abort();
    const controller = new AbortController();
    current = controller;
    loading.value = true;
    error.value = "";
    data.value = null;
    try {
      const value = await loader(controller.signal);
      if (current === controller && !controller.signal.aborted) data.value = value;
    } catch (e) {
      if (current === controller && !controller.signal.aborted) error.value = e instanceof Error ? e.message : "请求失败";
    } finally {
      if (current === controller) loading.value = false;
    }
  }
  onScopeDispose(() => current?.abort());
  return { data, loading, error, reload };
}
