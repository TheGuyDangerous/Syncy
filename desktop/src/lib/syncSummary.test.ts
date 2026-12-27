import { expect, it } from "vitest";
import { folder, status, sync } from "../test/engineFeed";
import { takeStatus, type Port, type Sync } from "./feed";
import { summarize } from "./syncSummary";
import { syncWords, waitingText } from "./syncWords";

const DONE = { state: "up_to_date", last_success: "2026-01-02T00:00:00Z" } as const;
const NOT_SHARED = { last_error: "the other device does not offer this folder" };
const PHOTOS = folder("Photos");
const MUSIC = folder("Music");

const sum = (syncs: Sync[], folders = [PHOTOS, MUSIC], sync_port: Port = { open: true }) =>
  summarize(takeStatus(null, status(syncs, { sync_port })), folders);

it.each([
  ["quiet", [sync(NOT_SHARED)]],
  ["waiting", [sync()]],
  ["waiting", [sync(DONE), sync({ folder_id: "Music" })]],
  ["checking", [sync({ state: "syncing" })]],
  ["quiet", [sync({ state: "syncing", ...NOT_SHARED })]],
  ["up_to_date", [sync(DONE), sync({ device_id: "PC" }), sync({ folder_id: "Music", ...NOT_SHARED })]],
  ["unfinished", [sync(DONE), sync({ device_id: "PC", state: "waiting", files_waiting: 1 })]],
  ["failed", [sync({ state: "waiting", files_waiting: 1 }), sync({ folder_id: "Music", state: "failed", last_error: "x" })]],
  ["failed", [sync(DONE), sync({ folder_id: "Music", state: "failed", last_error: "x" })]],
  ["syncing", [sync({ state: "failed", last_error: "x" }), sync({ folder_id: "Music", state: "syncing", files_left: 1 })]],
] as const)("is %s", (kind, syncs) => {
  expect(sum([...syncs]).kind).toBe(kind);
});

it("leaves out paused and removed folders, and does not wait for a folder that only sends", () => {
  const failed = sync({ state: "failed", last_error: "x" });
  expect(sum([failed], [folder("Photos", { paused: true })]).kind).toBe("quiet");
  expect(sum([failed], [MUSIC]).failures).toEqual([]);
  expect(sum([sync({ state: "syncing", files_left: 1 })], [MUSIC]).kind).toBe("quiet");
  expect(sum([sync()], [folder("Photos", { direction: "sendonly" })]).kind).toBe("quiet");
  expect(sum([failed], [folder("Photos", { direction: "sendonly" })]).kind).toBe("failed");
});

it("says once what went wrong for the same reason", () => {
  const failed = { state: "failed", last_error: "lost" } as const;
  const all = [sync(failed), sync({ ...failed, device_id: "PC" }), sync({ ...failed, folder_id: "Music" })];
  expect(sum(all).failures).toEqual([
    { error: "lost", ids: ["Photos", "Music"], folders: ["Photos", "Music"], devices: ["NAS", "PC"] },
  ]);
});

it("adds up what is left, and takes the newest success", () => {
  const busy = { state: "syncing", files_left: 2, bytes_left: 10, bytes_per_second: 5 } as const;
  const older = { ...busy, device_id: "PC", last_success: "2026-01-01T00:00:00Z" };
  expect(sum([sync({ ...busy, last_success: DONE.last_success }), sync(older)])).toMatchObject({
    filesLeft: 4,
    bytesLeft: 20,
    bytesPerSecond: 10,
    lastSuccess: DONE.last_success,
  });
});

it("puts a closed port first", () => {
  const closed = sum([sync(DONE)], [PHOTOS], { open: false, error: "busy" });
  expect(closed).toMatchObject({ kind: "stopped", portError: "busy" });
});

it("counts the folders that wait", () => {
  expect(waitingText(sum([sync(), sync({ folder_id: "Music" })]).waiting)).toMatch(/^2 folders/);
});

it("counts a file that is still written once, and names it", () => {
  const film = { state: "waiting", files_waiting: 1, waiting_for: "film.mov" } as const;
  const one = sum([sync(film), sync({ ...film, device_id: "PC" })]);
  expect(syncWords(one)).toEqual({
    title: "Waiting for 1 file",
    detail: "Still being written: film.mov. Everything else is up to date.",
  });
  const more = sum([sync(film), sync({ ...film, folder_id: "Music", files_waiting: 2 })]);
  expect(syncWords(more)).toEqual({
    title: "Waiting for 3 files",
    detail: "Still being written: film.mov and 2 more. Everything else is up to date.",
  });
});

it("counts only files of folders that wait now, and does not hide a folder without a device", () => {
  const film = sync({ state: "waiting", files_waiting: 1, waiting_for: "film.mov" });
  const before = { files_waiting: 5, waiting_for: "old.mov" };
  const gone = sync({ ...before, device_id: "PC", last_error: "the other device does not offer this folder" });
  expect(syncWords(sum([gone, film, sync({ folder_id: "Music" })]))).toEqual({
    title: "Waiting for 1 file",
    detail: "Still being written: film.mov.",
  });
});
