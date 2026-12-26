import { expect, it } from "vitest";
import { status, sync } from "../test/engineFeed";
import { takeEvent, takeStatus, type Feed, type Sync } from "./feed";

const event = (feed: Feed | null, name: string, data: object) => takeEvent(feed, { name, data });
const step = (feed: Feed | null, entry: Sync) => event(feed, "progress", { sync: entry });
const start = (entry: Sync) => takeStatus(null, status([entry]));

it("knows nothing when the engine is too old to tell", () => {
  expect(takeStatus(start(sync()), status())).toBeNull();
  expect(step(null, sync())).toBeNull();
});

it("keeps the result of the last round while the next one only compares", () => {
  const checking = step(start(sync({ state: "up_to_date" })), sync({ state: "syncing" }));
  expect(checking?.syncs[0]).toMatchObject({ settled: "up_to_date", working: false });
});

it("works from the first file that is left until the round is over", () => {
  let feed = step(start(sync({ state: "up_to_date" })), sync({ state: "syncing", files_left: 1 }));
  expect(feed?.syncs[0].working).toBe(true);
  feed = step(feed, sync({ state: "syncing" }));
  expect(feed?.syncs[0].working).toBe(true);
  feed = step(feed, sync({ state: "failed", files_left: 1, last_error: "x" }));
  expect(feed?.syncs[0]).toMatchObject({ settled: "failed", working: false });
  feed = step(feed, sync({ state: "syncing" }));
  expect(feed?.syncs[0].working).toBe(false);
});

it("understands a round that ran already when it connected", () => {
  const known = start(sync({ state: "syncing", last_success: "2026-01-01T00:00:00Z" }));
  expect(known?.syncs[0].settled).toBe("up_to_date");
  const failed = start(sync({ state: "syncing", last_success: "2026-01-01T00:00:00Z", last_error: "x" }));
  expect(failed?.syncs[0].settled).toBeUndefined();
});

it("marks every device of a folder that cannot be read", () => {
  const feed = takeStatus(null, status([sync(), sync({ device_id: "PC" }), sync({ folder_id: "Music" })]));
  const next = event(feed, "error", { folder_id: "Photos", error: "cannot read the folder: gone" });
  expect(next?.syncs.map((s) => s.settled)).toEqual(["failed", "failed", "idle"]);
  const retried = event(next, "sync_started", { sync: sync({ state: "syncing" }) });
  const entry = retried?.syncs.find((s) => s.folder_id === "Photos" && s.device_id === "NAS");
  expect(entry?.last_error).toBe("cannot read the folder: gone");
});

it("keeps the order of the devices, so that a fault is not read out again", () => {
  const feed = takeStatus(null, status([sync(), sync({ device_id: "PC" })]));
  const next = step(feed, sync({ state: "syncing" }));
  expect(next?.syncs.map((s) => s.device_id)).toEqual(["NAS", "PC"]);
  const more = step(next, sync({ device_id: "TV" }));
  expect(more?.syncs.map((s) => s.device_id)).toEqual(["NAS", "PC", "TV"]);
});

it("closes the port on an error that names no folder", () => {
  expect(event(start(sync()), "error", { error: "bind: busy" })?.port).toEqual({
    open: false,
    error: "bind: busy",
  });
});

it("remembers when a device was seen, and ignores what it does not know", () => {
  const feed = start(sync());
  const time = "2026-01-01T00:00:00Z";
  expect(event(feed, "device_seen", { device_id: "NAS", time })?.peers).toEqual([
    { device_id: "NAS", last_seen: time },
  ]);
  expect(event(feed, "something_new", { time })).toBe(feed);
});
