import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError, errorMessage } from "./api";
import { useEngine } from "./engine";
import { GIVE_UP_MS } from "./shareAnswer";

export interface ApiResult<T> {
  data: T | null;
  error: string | null;
  loading: boolean;
  answers: number;
  busy: boolean;
  reload: () => void;
  refresh: () => void;
}

interface ApiState<T> {
  data: T | null;
  error: string | null;
  unreachable: boolean;
  busy: boolean;
  answers: number;
}

const cache = new Map<string, unknown>();

const mounted = new Map<string, Set<() => void>>();

export function clearApiCache(): void {
  cache.clear();
}

export function refreshApi(cacheKey: string): void {
  mounted.get(cacheKey)?.forEach((reload) => reload());
}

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

  useEffect(() => {
    if (engine === "online" && failed.current) {
      failed.current = false;
      reload();
    }
  }, [engine, reload]);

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
