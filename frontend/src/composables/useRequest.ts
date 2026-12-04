import { ref, shallowRef, onScopeDispose } from "vue";

/**
 * `keepPrevious`: keep showing the previous result while a reload is in flight (e.g. pagination),
 * instead of resetting to null and flashing the loading skeleton.
 */
export function useRequest<T>(loader: (signal: AbortSignal) => Promise<T>, options: { keepPrevious?: boolean } = {}) {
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
    if (!options.keepPrevious) data.value = null;
    try {
      const value = await loader(controller.signal);
      if (current === controller && !controller.signal.aborted) data.value = value;
    } catch (e) {
      if (current === controller && !controller.signal.aborted) { error.value = e instanceof Error ? e.message : "请求失败"; data.value = null; }
    } finally {
      if (current === controller) loading.value = false;
    }
  }
  onScopeDispose(() => current?.abort());
  return { data, loading, error, reload };
}
