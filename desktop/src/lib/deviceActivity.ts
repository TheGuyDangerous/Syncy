import type { Device } from "./api";
import type { Feed, LiveSync } from "./feed";
import { isZeroTime } from "./format";
import { latest } from "./syncSummary";

const withDevice = (feed: Feed | null, id: string): LiveSync[] =>
  feed?.syncs.filter((s) => s.device_id === id) ?? [];

export function syncedLast(id: string, feed: Feed | null): string | undefined {
  return latest(withDevice(feed, id));
}

export function seenLast({ id, last_seen }: Device, feed: Feed | null): string {
  if (withDevice(feed, id).some((s) => s.state === "syncing")) return new Date().toISOString();
  const peer = feed?.peers.find((p) => p.device_id === id);
  return [last_seen, peer?.last_seen, syncedLast(id, feed)].reduce<string>((newest, time) => {
    if (!time || isZeroTime(time)) return newest;
    return isZeroTime(newest) || Date.parse(time) > Date.parse(newest) ? time : newest;
  }, last_seen);
}
