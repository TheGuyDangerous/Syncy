import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError, errorMessage } from "./api";
import { useEngine } from "./engine";
import { GIVE_UP_MS } from "./shareAnswer";

export interface ApiResult<T> {
  data: T | null;
  error: string | null;
  loading: boolean;
  /** How many requests have ended, well or badly. It changes with every one. */
  answers: number;
  /** A request is on its way, also while old data is on screen. */
  busy: boolean;
  /** Asks again now. It takes the place of a request that is still running. */
  reload: () => void;
  /** Asks again, but waits for a request that is still running. For timers. */
  refresh: () => void;
}

interface ApiState<T> {
  data: T | null;
  error: string | null;
  /** The last request failed because the engine could not be reached. */
  unreachable: boolean;
  busy: boolean;
  answers: number;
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

/**
 * Asks again `ms` after every answer, as long as `on` is true. Nothing is asked
 * while the window is hidden, but at once when it comes back.
 */
export function useRefresh(
  { refresh, answers }: Pick<ApiResult<unknown>, "refresh" | "answers">,
  ms: number,
  on = true,
): void {
  useEffect(() => {
    if (!on) return;
    const ask = () => {
      if (!document.hidden) refresh();
    };
    const t = window.setInterval(ask, ms);
    document.addEventListener("visibilitychange", ask);
    return () => {
      window.clearInterval(t);
      document.removeEventListener("visibilitychange", ask);
    };
  }, [refresh, answers, ms, on]);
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
    answers: 0,
  }));
  const [tick, setTick] = useState(0);
  const failed = useRef(false);
  /** When the running request was sent. */
  const runningSince = useRef<number | null>(null);

  useEffect(() => {
    let live = true;
    runningSince.current = Date.now();
    setState((s) => (s.busy ? s : { ...s, busy: true }));
    fetcher()
      .then((data) => {
        if (!live) return;
        runningSince.current = null;
        failed.current = false;
        if (cacheKey) cache.set(cacheKey, data);
        setState((s) => ({
          data,
          error: null,
          unreachable: false,
          busy: false,
          answers: s.answers + 1,
        }));
      })
      .catch((e: unknown) => {
        if (!live) return;
        runningSince.current = null;
        failed.current = true;
        setState((s) => ({
          data: s.data,
          error: errorMessage(e),
          unreachable: e instanceof ApiError && e.unreachable,
          busy: false,
          answers: s.answers + 1,
        }));
      });
    return () => {
      live = false;
    };
  }, [tick]);

  const reload = useCallback(() => setTick((t) => t + 1), []);

  // A slow answer must arrive some time, so it is not dropped for a new request.
  // One that never comes must not stop the refresh for good either.
  const refresh = useCallback(() => {
    const since = runningSince.current;
    if (since === null || Date.now() - since > GIVE_UP_MS) reload();
  }, [reload]);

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
    answers: state.answers,
    busy: state.busy,
    reload,
    refresh,
  };
}
