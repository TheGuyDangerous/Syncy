import type { Device } from "../lib/api";
import { useEngine, type EngineState } from "../lib/engine";
import { isRecent, isZeroTime, shortId, timeAgo } from "../lib/format";
import { StatusText } from "./StatusDot";

export function isInvited(d: Device): boolean {
  return !d.trusted && !!d.pending_outgoing;
}

export function isOnline(d: Device, engine: EngineState): boolean {
  return engine !== "offline" && d.trusted && isRecent(d.last_seen);
}

export function Presence({ device }: { device: Device }) {
  const engine = useEngine();
  if (isInvited(device)) return "Waiting for them to accept";
  if (isOnline(device, engine)) return <StatusText tone="ok" label="Online" />;
  return isZeroTime(device.last_seen) ? "Not seen yet" : `Seen ${timeAgo(device.last_seen)}`;
}

export function DeviceId({ id, name }: { id: string; name?: string }) {
  return (
    <span className={name ? "mono" : undefined} title={id}>
      {name ? shortId(id) : "No name"}
    </span>
  );
}
