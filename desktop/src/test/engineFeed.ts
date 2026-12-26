import type { Device, Folder, Status } from "../lib/api";
import type { Sync } from "../lib/feed";

export const folder = (id: string, more: Partial<Folder> = {}): Folder => ({
  id,
  label: id,
  path: `/${id}`,
  direction: "sendreceive",
  paused: false,
  added_at: "",
  ...more,
});

export const device = (id: string, more: Partial<Device> = {}): Device => ({
  id,
  name: `Name of ${id}`,
  trusted: true,
  last_seen: "0001-01-01T00:00:00Z",
  added_at: "",
  ...more,
});

export const sync = (more: Partial<Sync> = {}): Sync => ({
  folder_id: "Photos",
  device_id: "NAS",
  state: "idle",
  files_left: 0,
  bytes_left: 0,
  bytes_per_second: 0,
  ...more,
});

export const status = (syncs?: Sync[], more: Partial<Status> = {}): Status => ({
  device_id: "SELF",
  folders: 1,
  devices: 1,
  ...(syncs ? { syncs, peers: [], sync_port: { open: true } } : {}),
  ...more,
});

export function eventStream() {
  const encoder = new TextEncoder();
  let out!: ReadableStreamDefaultController<Uint8Array>;
  const body = new ReadableStream<Uint8Array>({ start: (controller) => void (out = controller) });
  const text = (raw: string) => out.enqueue(encoder.encode(raw));
  const send = (type: string, data: object = {}) =>
    text(`event: ${type}\ndata: ${JSON.stringify({ type, time: new Date().toISOString(), ...data })}\n\n`);
  return {
    response: new Response(body),
    text,
    state: (body: Status) => send("state", body),
    sync: (type: string, entry: Sync, more: object = {}) => send(type, { sync: entry, ...more }),
    send,
    end: () => out.close(),
  };
}
