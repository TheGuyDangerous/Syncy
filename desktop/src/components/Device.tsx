import type { Device } from "../lib/api";
import { useEngine, type EngineState } from "../lib/engine";
import { isRecent, isZeroTime, shortId, timeAgo } from "../lib/format";
import { StatusText } from "./StatusDot";

/** A request was sent and the other side has not answered it yet. */
export function isInvited(d: Device): boolean {
  return !d.trusted && !!d.pending_outgoing;
}

/** Without the engine nobody knows who is online, whatever the old data says. */
export function isOnline(d: Device, engine: EngineState): boolean {
  return engine !== "offline" && d.trusted && isRecent(d.last_seen);
}

/** When a device was last there, for the right side of its row. */
export function Presence({ device }: { device: Device }) {
  const engine = useEngine();
  if (isInvited(device)) return "Waiting for them to accept";
  if (isOnline(device, engine)) return <StatusText tone="ok" label="Online" />;
  return isZeroTime(device.last_seen) ? "Not seen yet" : `Seen ${timeAgo(device.last_seen)}`;
}

/** The line under a device's name. Without a name the id is already the title. */
export function DeviceId({ id, name }: { id: string; name?: string }) {
  return (
    <span className={name ? "mono" : undefined} title={id}>
      {name ? shortId(id) : "No name"}
    </span>
  );
}
