import { expect, it } from "vitest";
import { device, status, sync } from "../test/engineFeed";
import { seenLast, syncedLast } from "./deviceActivity";
import { takeStatus } from "./feed";

const EARLY = "2026-01-01T00:00:00Z";
const LATE = "2026-01-02T00:00:00Z";
const nas = device("NAS", { last_seen: EARLY });
const feed = (entry = sync(), last_seen?: string) =>
  takeStatus(null, status([entry], { peers: [{ device_id: "NAS", last_seen }] }));

it("takes the newest sign of a device", () => {
  expect(seenLast(nas, null)).toBe(EARLY);
  expect(seenLast(nas, feed())).toBe(EARLY);
  expect(seenLast(nas, feed(sync(), LATE))).toBe(LATE);
  expect(seenLast(nas, feed(sync({ last_success: LATE }), EARLY))).toBe(LATE);
  expect(seenLast(device("NAS"), feed(sync(), LATE))).toBe(LATE);
});

it("counts a device as here for as long as a sync with it runs", () => {
  const seen = seenLast(nas, feed(sync({ state: "syncing" }), EARLY));
  expect(Date.now() - Date.parse(seen)).toBeLessThan(1000);
});

it("knows the last sync of one device only", () => {
  expect(syncedLast("NAS", feed(sync({ last_success: LATE })))).toBe(LATE);
  expect(syncedLast("PC", feed(sync({ last_success: LATE })))).toBeUndefined();
});
