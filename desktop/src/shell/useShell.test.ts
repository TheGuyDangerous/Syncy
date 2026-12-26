import { invoke } from "@tauri-apps/api/core";
import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { api, ApiError } from "../lib/api";
import { reportEngine, resetEngine } from "../lib/engine";
import { clearApiCache } from "../lib/useApi";
import { useShell } from "./useShell";

beforeEach(() => {
  vi.useFakeTimers();
  clearApiCache();
  resetEngine();
  reportEngine(true);
  vi.spyOn(api, "status").mockResolvedValue({ device_id: "SELF", folders: 0, devices: 0 });
  vi.spyOn(api, "folders").mockResolvedValue([]);
  vi.spyOn(api, "conflicts").mockResolvedValue([]);
  vi.spyOn(api, "friendRequests").mockResolvedValue([]);
});
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

const wait = (ms = 0) => act(async () => void (await vi.advanceTimersByTimeAsync(ms)));
const show = async () => {
  const { result } = renderHook(useShell);
  await wait();
  return result;
};

it.each([
  ["requests", "friendRequests"],
  ["conflicts", "conflicts"],
] as const)("does not claim to know the %s when it could not ask", async (_, call) => {
  const shell = await show();
  expect(shell.current.known).toBe(true);
  vi.spyOn(api, call).mockRejectedValue(new Error("metadata: closed"));
  await wait(15_000);
  expect(shell.current.known).toBe(false);
});

it("starts the engine again and waits for it", async () => {
  const shell = await show();
  vi.mocked(api.status).mockImplementation(() => {
    reportEngine(false);
    return Promise.reject(new ApiError("gone", undefined, true));
  });
  await wait(15_000);
  expect(shell.current.engine).toBe("offline");

  act(() => shell.current.retry());
  await wait();
  expect(invoke).toHaveBeenCalledWith("start_engine");
  expect(shell.current.engine).toBe("connecting");

  vi.mocked(api.status).mockImplementation(async () => {
    reportEngine(true);
    return { device_id: "SELF", folders: 0, devices: 0 };
  });
  await wait(1500);
  expect(shell.current.engine).toBe("online");
});
