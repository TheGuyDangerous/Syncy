import type { Device } from "../lib/api";
import { isRecent, isZeroTime, shortId, timeAgo } from "../lib/format";
import { StatusText } from "./StatusDot";

/** A request was sent and the other side has not answered it yet. */
export function isInvited(d: Device): boolean {
  return !d.trusted && !!d.pending_outgoing;
}

export function isOnline(d: Device): boolean {
  return d.trusted && isRecent(d.last_seen);
}

/** When a device was last there, for the right side of its row. */
export function Presence({ device }: { device: Device }) {
  if (isInvited(device)) return "Waiting for them to accept";
  if (isOnline(device)) return <StatusText tone="ok" label="Online" />;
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
