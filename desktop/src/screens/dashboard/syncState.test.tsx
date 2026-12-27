import { act, render, screen } from "@testing-library/react";
import { invoke } from "@tauri-apps/api/core";
import { fetch } from "@tauri-apps/plugin-http";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { api, type Status } from "../../lib/api";
import { reportEngine, resetEngine } from "../../lib/engine";
import { followEngine, resetFeed } from "../../lib/events";
import type { Sync } from "../../lib/feed";
import { clearApiCache } from "../../lib/useApi";
import { device, eventStream, folder, status, sync } from "../../test/engineFeed";
import Dashboard from "../Dashboard";

vi.mock("@tauri-apps/plugin-http", () => ({ fetch: vi.fn() }));

const MB = 1024 * 1024;
const LOST = "lost the connection to the device: timeout: no recent network activity";
let stream: ReturnType<typeof eventStream>;
let stop = () => {};

beforeEach(() => {
  vi.useFakeTimers({ now: new Date("2026-03-18T14:00:00") });
  clearApiCache();
  resetFeed();
  resetEngine();
  reportEngine(true);
  stream = eventStream();
  vi.mocked(invoke).mockResolvedValue({ base_url: "http://engine", token: "t" });
  vi.mocked(fetch).mockResolvedValueOnce(stream.response);
  vi.spyOn(api, "folders").mockResolvedValue([folder("Photos"), folder("Music")]);
  vi.spyOn(api, "devices").mockResolvedValue([device("NAS")]);
  vi.spyOn(api, "conflicts").mockResolvedValue([]);
  vi.spyOn(api, "friendRequests").mockResolvedValue([]);
});
afterEach(() => {
  stop();
  vi.useRealTimers();
  vi.restoreAllMocks();
});

const wait = (ms = 200) => act(async () => void (await vi.advanceTimersByTimeAsync(ms)));
const title = () => screen.getByRole("heading", { level: 1 }).textContent;
const lead = () => document.querySelector(".lead")?.textContent;
const show = async (first: Status) => {
  vi.spyOn(api, "status").mockResolvedValue(first);
  stop = followEngine();
  render(<Dashboard />);
  await wait();
};
const send = async (type: string, entry: Sync) => {
  stream.sync(type, entry);
  await wait();
};
const busy = (files_left: number, bytes_left: number) =>
  sync({ state: "syncing", files_left, bytes_left, bytes_per_second: 20 * MB });

it("counts down while files arrive, and then says up to date with the time", async () => {
  await show(status([sync()]));
  expect(title()).toBe("Nothing needs your attention");
  expect(lead()).toMatch(/^1 folder hasn't synced since Syncy started/);

  await send("sync_started", sync({ state: "syncing" }));
  expect(title()).toBe("Checking your files");
  await send("progress", busy(12, 140 * MB));
  expect(title()).toBe("Syncing…");
  expect(lead()).toBe("12 files left, 140 MB at 20.0 MB/s.");
  await send("file_received", busy(1, 2 * MB));
  expect(lead()).toBe("1 file left, 2.0 MB at 20.0 MB/s.");
  await send("file_received", busy(0, 0));
  expect(lead()).toBe("Almost done.");
  await send("sync_finished", sync({ state: "up_to_date", last_success: new Date().toISOString() }));
  expect(title()).toBe("Up to date");
  expect(lead()).toMatch(/^Last sync today at .*2:00/);
  expect(screen.getByText("Online")).toBeTruthy();
  expect(screen.getByText(/Last sync just now/)).toBeTruthy();
});

it("shows a file that is still written as waiting, also during the next look", async () => {
  const film = { files_waiting: 1, waiting_for: "film.mov", last_success: new Date().toISOString() };
  await show(status([sync({ state: "waiting", ...film })]));
  expect(title()).toBe("Waiting for 1 file");
  expect(lead()).toMatch(/^Still being written: film\.mov\./);
  await send("sync_started", sync({ state: "syncing", ...film }));
  expect(title()).toBe("Waiting for 1 file");
  expect(screen.queryByRole("alert")).toBeNull();
  await send("sync_finished", sync({ state: "up_to_date", last_success: film.last_success }));
  expect(title()).toBe("Up to date");
});

it("names the folder, the device and the reason, once for each fault", async () => {
  await show(status([sync({ state: "failed", last_error: LOST })]));
  expect(title()).toBe("1 folder didn't sync");
  const alert = screen.getByRole("alert");
  expect(alert.textContent).toBe("Couldn't sync PhotosWith Name of NAS: The connection was lost.");

  await send("sync_started", sync({ state: "syncing", last_error: LOST }));
  await send("progress", { ...busy(1, MB), last_error: LOST });
  expect(title()).toBe("Syncing…");
  expect(screen.getByRole("alert")).toBe(alert);
  await send("sync_finished", sync({ state: "up_to_date" }));
  expect(screen.queryByRole("alert")).toBeNull();
});

it("says when the sync port is closed", async () => {
  const error = "listen udp :22067: bind: address already in use";
  await show(status([sync()], { sync_port: { open: false, error } }));
  expect(title()).toBe("Sync is stopped");
  expect(screen.getByRole("alert").textContent).toContain("Another program uses it.");
});

it("still shows the state when a conflict or a request comes first", async () => {
  vi.mocked(api.conflicts).mockResolvedValue([{ folder_id: "Photos", path: "a.txt" }]);
  await show(status([busy(3, 0)]));
  expect(title()).toBe("1 file needs a decision");
  expect(screen.getByText("Syncing…")).toBeTruthy();
  expect(screen.getByText("3 files left.")).toBeTruthy();
});

it("does not hide a request behind a fault", async () => {
  vi.mocked(api.friendRequests).mockResolvedValue([{ from_id: "x", name: "", created_at: "" }]);
  await show(status([sync({ state: "failed", last_error: LOST })]));
  expect(title()).toBe("1 folder didn't sync");
  expect(screen.getByRole("button", { name: "See requests" })).toBeTruthy();
});

it("works as before with an engine that has no feed", async () => {
  vi.mocked(fetch).mockReset().mockImplementation(async () => new Response("", { status: 404 }));
  await show(status());
  expect(title()).toBe("Nothing needs your attention");
  expect(lead()).toBe("No conflicts, and no one is waiting for an answer.");
  expect(screen.getByText("Not seen yet")).toBeTruthy();
  expect(screen.queryByRole("alert")).toBeNull();
});

it("claims nothing about the files when the engine is gone", async () => {
  await show(status([sync({ state: "failed", last_error: LOST })]));
  act(() => reportEngine(false));
  expect(title()).toBe("Dashboard");
  expect(screen.queryByRole("alert")).toBeNull();
});
