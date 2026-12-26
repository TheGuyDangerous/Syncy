import type { Device } from "../lib/api";
import { seenLast, syncedLast } from "../lib/deviceActivity";
import { useEngine, type EngineState } from "../lib/engine";
import { useFeed } from "../lib/events";
import type { Feed } from "../lib/feed";
import { isRecent, isZeroTime, shortId, timeAgo } from "../lib/format";
import { StatusText } from "./StatusDot";

export function isInvited(d: Device): boolean {
  return !d.trusted && !!d.pending_outgoing;
}

export function isOnline(d: Device, engine: EngineState, feed: Feed | null): boolean {
  return engine !== "offline" && d.trusted && isRecent(seenLast(d, feed));
}

export function Presence({ device }: { device: Device }) {
  const engine = useEngine();
  const feed = useFeed();
  if (isInvited(device)) return "Waiting for them to accept";
  if (isOnline(device, engine, feed)) return <StatusText tone="ok" label="Online" />;
  const seen = seenLast(device, feed);
  return isZeroTime(seen) ? "Not seen yet" : `Seen ${timeAgo(seen)}`;
}

export function DeviceId({ id, name }: { id: string; name?: string }) {
  return (
    <span className={name ? "mono" : undefined} title={id}>
      {name ? shortId(id) : "No name"}
    </span>
  );
}

export function DeviceFacts({ device: { id, name } }: { device: Device }) {
  const synced = syncedLast(id, useFeed());
  return (
    <>
      <DeviceId id={id} name={name} />
      {synced ? ` · Last sync ${timeAgo(synced)}` : null}
    </>
  );
}
