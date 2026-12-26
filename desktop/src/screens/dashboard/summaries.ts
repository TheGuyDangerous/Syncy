import { isOnline } from "../../components/Device";
import type { Device, Folder } from "../../lib/api";
import type { EngineState } from "../../lib/engine";
import type { Feed } from "../../lib/feed";

export function folderSummary(folders: Folder[]): string {
  const total = folders.length;
  const paused = folders.filter((f) => f.paused).length;
  if (total === 0) return "None yet";
  if (total === 1) return paused ? "1, paused" : "1, active";
  if (paused === 0) return `${total}, all active`;
  return paused === total ? `${total}, all paused` : `${total}, ${paused} paused`;
}

export function deviceSummary(devices: Device[], engine: EngineState, feed: Feed | null): string {
  const total = devices.length;
  const online = devices.filter((d) => isOnline(d, engine, feed)).length;
  return online > 0 ? `${online} of ${total} online` : String(total);
}
