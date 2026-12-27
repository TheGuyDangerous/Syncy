import type { Status } from "./api";
import type { EngineEvent } from "./eventStream";

export type SyncState = "idle" | "syncing" | "up_to_date" | "waiting" | "failed";

export interface Sync {
  folder_id: string;
  device_id?: string;
  state: SyncState;
  last_success?: string;
  files_left: number;
  bytes_left: number;
  bytes_per_second: number;
  files_waiting?: number;
  waiting_for?: string;
  last_error?: string;
}

export interface Peer {
  device_id: string;
  last_seen?: string;
  last_error?: string;
}

export interface Port {
  open: boolean;
  address?: string;
  error?: string;
}

export interface LiveSync extends Sync {
  settled?: SyncState;
  working: boolean;
}

export interface Feed {
  port?: Port;
  syncs: LiveSync[];
  peers: Peer[];
}

interface EventBody {
  time: string;
  folder_id?: string;
  device_id?: string;
  error?: string;
  sync?: Sync;
}

const samePair = (a: Sync, b: Sync) =>
  a.folder_id === b.folder_id && a.device_id === b.device_id;

function follow(old: LiveSync | undefined, next: Sync): LiveSync {
  if (next.state !== "syncing") return { ...next, settled: next.state, working: false };
  const last_error = next.last_error ?? old?.last_error;
  const good = next.files_waiting ? "waiting" : "up_to_date";
  const before = !last_error && next.last_success ? good : undefined;
  const wasWorking = old?.state === "syncing" && old.working;
  return {
    ...next,
    last_error,
    settled: old?.settled ?? before,
    working: next.files_left > 0 || wasWorking,
  };
}

export function takeStatus(feed: Feed | null, status: Status): Feed | null {
  if (!status.syncs) return null;
  return {
    port: status.sync_port,
    syncs: status.syncs.map((s) => follow(feed?.syncs.find((old) => samePair(old, s)), s)),
    peers: status.peers ?? [],
  };
}

function takeSync(feed: Feed, sync: Sync): Feed {
  const old = feed.syncs.find((s) => samePair(s, sync));
  const next = follow(old, sync);
  return { ...feed, syncs: old ? feed.syncs.map((s) => (s === old ? next : s)) : [...feed.syncs, next] };
}

function takeError(feed: Feed, { folder_id, error }: EventBody): Feed {
  if (!folder_id) return { ...feed, port: { ...feed.port, open: false, error } };
  const fail = (s: LiveSync) => follow(s, { ...s, state: "failed", last_error: error });
  return { ...feed, syncs: feed.syncs.map((s) => (s.folder_id === folder_id ? fail(s) : s)) };
}

export function takeEvent(feed: Feed | null, { name, data }: EngineEvent): Feed | null {
  if (name === "state") return takeStatus(feed, data as Status);
  if (!feed) return null;
  const body = data as EventBody;
  if (body.sync) return takeSync(feed, body.sync);
  if (name === "error") return takeError(feed, body);
  if (name === "device_seen" && body.device_id) {
    const peers = feed.peers.filter((p) => p.device_id !== body.device_id);
    return { ...feed, peers: [...peers, { device_id: body.device_id, last_seen: body.time }] };
  }
  return feed;
}
