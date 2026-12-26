import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "./api";
import { engineState, reportEngine, resetEngine } from "./engine";
import { GIVE_UP_MS } from "./shareAnswer";
import { clearApiCache, refreshApi, useApi, useRefresh } from "./useApi";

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

it("asks again for shared data when another screen says so, until it is gone", async () => {
  const fetcher = vi.fn(() => answer(1));
  const { unmount } = renderHook(() => useApi(fetcher, "shell"));
  await settle();
  act(() => refreshApi("shell"));
  act(() => refreshApi("devices"));
  await settle();
  expect(fetcher).toHaveBeenCalledTimes(2);
  unmount();
  act(() => refreshApi("shell"));
  expect(fetcher).toHaveBeenCalledTimes(2);
});

describe("the refresh on a timer", () => {
  const useTimed = (fetcher: () => Promise<string>, on = true) => {
    const result = useApi(fetcher);
    useRefresh(result, 1000, on);
    return result;
  };
  const pass = (ms: number) => act(async () => void (await vi.advanceTimersByTimeAsync(ms)));
  const hide = (hidden: boolean) => {
    vi.spyOn(document, "hidden", "get").mockReturnValue(hidden);
    document.dispatchEvent(new Event("visibilitychange"));
  };
  afterEach(() => vi.restoreAllMocks());

  it("asks again after every answer, but not while it is off", async () => {
    const fetcher = vi.fn(() => answer("data") as Promise<string>);
    const { rerender } = renderHook(({ on }) => useTimed(fetcher, on), {
      initialProps: { on: true },
    });
    await settle();
    await pass(1000);
    await pass(1000);
    expect(fetcher).toHaveBeenCalledTimes(3);
    rerender({ on: false });
    await pass(5000);
    expect(fetcher).toHaveBeenCalledTimes(3);
  });

  it("waits for an answer that is slower than the timer", async () => {
    const fetcher = vi.fn(() => new Promise<string>((done) => setTimeout(done, 4500, "slow")));
    const { result } = renderHook(() => useTimed(fetcher));
    await pass(4400);
    expect(fetcher).toHaveBeenCalledTimes(1);
    expect(result.current.data).toBeNull();
    await pass(200);
    expect(result.current.data).toBe("slow");
    await pass(1000);
    expect(fetcher).toHaveBeenCalledTimes(2);
  });

  it("lets the user ask again at once, and gives up on an answer that never comes", async () => {
    const fetcher = vi.fn(() => new Promise<string>(() => {}));
    const { result } = renderHook(() => useTimed(fetcher));
    await settle();
    act(() => result.current.reload());
    expect(fetcher).toHaveBeenCalledTimes(2);
    await pass(GIVE_UP_MS);
    expect(fetcher).toHaveBeenCalledTimes(2);
    await pass(1000);
    expect(fetcher).toHaveBeenCalledTimes(3);
  });

  it("rests while the window is hidden, and asks as soon as it is back", async () => {
    const fetcher = vi.fn(() => answer("data") as Promise<string>);
    renderHook(() => useTimed(fetcher));
    await settle();
    act(() => hide(true));
    await pass(5000);
    expect(fetcher).toHaveBeenCalledTimes(1);
    act(() => hide(false));
    await settle();
    expect(fetcher).toHaveBeenCalledTimes(2);
  });
});
