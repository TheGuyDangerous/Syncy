import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ApiError } from "./api";
import { engineState, reportEngine, resetEngine } from "./engine";
import { clearApiCache, useApi } from "./useApi";

const noAnswer = () => {
  reportEngine(false);
  return Promise.reject(new ApiError("Can't reach the sync engine.", undefined, true));
};
const answer = <T>(data: T) => {
  reportEngine(true);
  return Promise.resolve(data);
};
const settle = () => act(async () => {});

beforeEach(() => {
  vi.useFakeTimers();
  resetEngine();
  clearApiCache();
});
afterEach(() => vi.useRealTimers());

it("shows no error while the engine is starting, and asks again when it is up", async () => {
  const fetcher = vi.fn(noAnswer as () => Promise<string>);
  const { result } = renderHook(() => useApi(fetcher));
  await settle();
  expect(result.current).toMatchObject({ error: null, loading: true, busy: false });

  fetcher.mockImplementation(() => answer("data"));
  act(() => reportEngine(true));
  await settle();
  expect(result.current).toMatchObject({ data: "data", error: null, loading: false });
  expect(fetcher).toHaveBeenCalledTimes(2);
});

it("shows the error when the engine has had enough time", async () => {
  const { result } = renderHook(() => useApi(noAnswer));
  await settle();
  act(() => void vi.advanceTimersByTime(10_000));
  expect(engineState()).toBe("offline");
  expect(result.current).toMatchObject({ error: "Can't reach the sync engine.", loading: false });
});

it("shows an error of a running engine at once", async () => {
  const { result } = renderHook(() =>
    useApi(() => {
      reportEngine(true);
      return Promise.reject(new ApiError("metadata: not found", 404));
    }),
  );
  await settle();
  expect(result.current).toMatchObject({ error: "metadata: not found", loading: false });
});

it("keeps old data when a refresh fails", async () => {
  const fetcher = vi.fn(() => answer("old") as Promise<string>);
  const { result } = renderHook(() => useApi(fetcher));
  await settle();
  fetcher.mockImplementation(noAnswer);
  act(() => result.current.reload());
  await settle();
  expect(result.current).toMatchObject({ data: "old", error: "Can't reach the sync engine." });
});

it("starts with the last answer when it has a cache key", async () => {
  const first = renderHook(() => useApi(() => answer("cached"), "key"));
  await settle();
  first.unmount();
  const second = renderHook(() => useApi(() => new Promise<string>(() => {}), "key"));
  expect(second.result.current.data).toBe("cached");
});
