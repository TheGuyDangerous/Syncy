import { afterEach, expect, it, vi } from "vitest";
import { invoke } from "@tauri-apps/api/core";
import { fetch } from "@tauri-apps/plugin-http";
import { api } from "./api";
import { engineState } from "./engine";

vi.mock("@tauri-apps/plugin-http", () => ({ fetch: vi.fn() }));

const info = { base_url: "http://engine", token: "t" };
const reply = (body: unknown, status = 200) =>
  vi.mocked(fetch).mockResolvedValueOnce(new Response(JSON.stringify(body), { status }));

afterEach(() => vi.useRealTimers());

it("takes versions in both spellings of the engine", async () => {
  vi.mocked(invoke).mockResolvedValue(info);
  const version = { stamp: "20260318-091500", path: "a.txt", mod_time: "2026-03-18T09:15:00Z", size: 3 };
  reply([version]);
  expect(await api.versions("docs", "a.txt")).toEqual([version]);
  reply([{ Stamp: version.stamp, Path: version.path, ModTime: version.mod_time, Size: version.size }]);
  expect(await api.versions("docs", "a.txt")).toEqual([version]);
});

it("asks for the files with versions, and to restore one", async () => {
  vi.mocked(invoke).mockResolvedValue(info);
  const files = [{ path: "docs/a.txt", versions: 2, missing: false }];
  reply(files);
  expect(await api.versionedFiles("my docs")).toEqual(files);
  expect(vi.mocked(fetch)).toHaveBeenLastCalledWith(
    "http://engine/folders/my%20docs/versions",
    expect.anything(),
  );
  reply({ kept: "2" });
  expect(await api.restoreVersion("my docs", "docs/a.txt", "1")).toEqual({ kept: "2" });
  expect(vi.mocked(fetch)).toHaveBeenLastCalledWith(
    "http://engine/folders/my%20docs/versions/restore",
    expect.objectContaining({ method: "POST", body: '{"path":"docs/a.txt","stamp":"1"}' }),
  );
});

it("counts any answer as a running engine, also an error", async () => {
  vi.mocked(invoke).mockResolvedValue(info);
  reply({ error: "metadata: not found" }, 404);
  await expect(api.status()).rejects.toMatchObject({
    message: "metadata: not found",
    status: 404,
    unreachable: false,
  });
  expect(engineState()).toBe("online");

  vi.mocked(fetch).mockRejectedValueOnce(new Error("connection refused"));
  await expect(api.status()).rejects.toMatchObject({ unreachable: true });
  expect(engineState()).toBe("offline");
});

it("sends only the changed settings of a folder", async () => {
  vi.mocked(invoke).mockResolvedValue(info);
  reply({ id: "my docs", paused: true });
  expect(await api.editFolder("my docs", { paused: true })).toEqual({ id: "my docs", paused: true });
  expect(fetch).toHaveBeenLastCalledWith(
    "http://engine/folders/my%20docs",
    expect.objectContaining({ method: "PATCH", body: '{"paused":true}' }),
  );
});

it("walks through the folders for conflicts once for everyone who asks", async () => {
  vi.useFakeTimers();
  vi.mocked(invoke).mockResolvedValue(info);
  vi.mocked(fetch).mockReset();
  const calls = () => vi.mocked(fetch).mock.calls.length;
  const found = [{ folder_id: "docs", path: "a.txt" }];

  reply(found);
  expect(await Promise.all([api.conflicts(), api.conflicts()])).toEqual([found, found]);
  expect(await api.conflicts()).toEqual(found);
  expect(calls()).toBe(1);

  vi.advanceTimersByTime(10_000);
  reply({ error: "walk failed" }, 500);
  await expect(api.conflicts()).rejects.toThrow("walk failed");
  reply([]);
  expect(await api.conflicts()).toEqual([]);
  expect(calls()).toBe(3);

  reply(undefined);
  await api.removeFolder("docs");
  reply(found);
  expect(await api.conflicts()).toEqual(found);
  expect(calls()).toBe(5);
});
