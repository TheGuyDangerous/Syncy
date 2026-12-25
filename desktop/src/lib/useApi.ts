import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError, errorMessage } from "./api";
import { useEngine } from "./engine";

export interface ApiResult<T> {
  data: T | null;
  error: string | null;
  loading: boolean;
  /** A request is on its way, also while old data is on screen. */
  busy: boolean;
  reload: () => void;
}

interface ApiState<T> {
  data: T | null;
  error: string | null;
  /** The last request failed because the engine could not be reached. */
  unreachable: boolean;
  busy: boolean;
}

// The last good answer per key, so that a screen opens with content.
const cache = new Map<string, unknown>();

// The `reload` of everything on screen, per key.
const mounted = new Map<string, Set<() => void>>();

/** For tests. */
export function clearApiCache(): void {
  cache.clear();
}

/**
 * Asks again for data that another part of the window shows. For example, the
 * count in the sidebar after a request was answered on the Devices screen.
 */
export function refreshApi(cacheKey: string): void {
  mounted.get(cacheKey)?.forEach((reload) => reload());
}

/** Calls `reload` every `ms`, as long as `on` is true. */
export function useRefresh(reload: () => void, ms: number, on = true): void {
  useEffect(() => {
    if (!on) return;
    const t = window.setInterval(reload, ms);
    return () => window.clearInterval(t);
  }, [reload, ms, on]);
}

/**
 * Loads once on mount and again on `reload`. Old data stays when a refresh fails.
 * With `cacheKey` the last good answer is there in the first frame.
 */
export function useApi<T>(fetcher: () => Promise<T>, cacheKey?: string): ApiResult<T> {
  const engine = useEngine();
  const [state, setState] = useState<ApiState<T>>(() => ({
    data: cacheKey ? ((cache.get(cacheKey) as T | undefined) ?? null) : null,
    error: null,
    unreachable: false,
    busy: true,
  }));
  const [tick, setTick] = useState(0);
  const failed = useRef(false);

  useEffect(() => {
    let live = true;
    setState((s) => (s.busy ? s : { ...s, busy: true }));
    fetcher()
      .then((data) => {
        if (!live) return;
        failed.current = false;
        if (cacheKey) cache.set(cacheKey, data);
        setState({ data, error: null, unreachable: false, busy: false });
      })
      .catch((e: unknown) => {
        if (!live) return;
        failed.current = true;
        setState((s) => ({
          data: s.data,
          error: errorMessage(e),
          unreachable: e instanceof ApiError && e.unreachable,
          busy: false,
        }));
      });
    return () => {
      live = false;
    };
  }, [tick]);

  const reload = useCallback(() => setTick((t) => t + 1), []);

  useEffect(() => {
    if (!cacheKey) return;
    const all = mounted.get(cacheKey) ?? new Set();
    mounted.set(cacheKey, all.add(reload));
    return () => void all.delete(reload);
  }, [cacheKey, reload]);

  // The engine is back: whatever failed asks again by itself.
  useEffect(() => {
    if (engine === "online" && failed.current) {
      failed.current = false;
      reload();
    }
  }, [engine, reload]);

  // Right after the start the engine is not up yet. That is still loading.
  const waiting = engine === "connecting" && state.unreachable;
  return {
    data: state.data,
    error: waiting ? null : state.error,
    loading: state.busy || waiting,
    busy: state.busy,
    reload,
  };
}
