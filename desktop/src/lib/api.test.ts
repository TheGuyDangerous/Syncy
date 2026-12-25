import { expect, it, vi } from "vitest";
import { invoke } from "@tauri-apps/api/core";
import { fetch } from "@tauri-apps/plugin-http";
import { api } from "./api";
import { engineState } from "./engine";

vi.mock("@tauri-apps/plugin-http", () => ({ fetch: vi.fn() }));

const info = { base_url: "http://engine", token: "t" };
const reply = (body: unknown, status = 200) =>
  vi.mocked(fetch).mockResolvedValueOnce(new Response(JSON.stringify(body), { status }));

it("takes versions in both spellings of the engine", async () => {
  vi.mocked(invoke).mockResolvedValue(info);
  const version = { stamp: "20260318-091500", path: "a.txt", mod_time: "2026-03-18T09:15:00Z", size: 3 };
  reply([version]);
  expect(await api.versions("docs", "a.txt")).toEqual([version]);
  reply([{ Stamp: version.stamp, Path: version.path, ModTime: version.mod_time, Size: version.size }]);
  expect(await api.versions("docs", "a.txt")).toEqual([version]);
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
