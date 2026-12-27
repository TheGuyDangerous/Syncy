import type { Folder } from "./api";
import type { Feed, LiveSync } from "./feed";

export type SyncKind =
  | "unknown"
  | "stopped"
  | "syncing"
  | "failed"
  | "checking"
  | "waiting"
  | "unfinished"
  | "up_to_date"
  | "quiet";

export interface Failure {
  error: string;
  ids: string[];
  folders: string[];
  devices: string[];
}

export interface SyncSummary {
  kind: SyncKind;
  portError?: string;
  failures: Failure[];
  filesLeft: number;
  bytesLeft: number;
  bytesPerSecond: number;
  waiting: number;
  unfinished: number;
  unfinishedName: string;
  lastSuccess?: string;
}

const NOTHING: SyncSummary = {
  kind: "unknown",
  failures: [],
  filesLeft: 0,
  bytesLeft: 0,
  bytesPerSecond: 0,
  waiting: 0,
  unfinished: 0,
  unfinishedName: "",
};

const add = <T>(list: T[], item: T | undefined) =>
  item && !list.includes(item) ? [...list, item] : list;

const neverMet = (s: LiveSync) => s.settled === "idle" && !s.last_error;
const isChecking = (s: LiveSync) =>
  s.state === "syncing" && !s.last_error && (!s.settled || s.settled === "idle");
const sum = (syncs: LiveSync[], key: "files_left" | "bytes_left" | "bytes_per_second") =>
  syncs.reduce((total, s) => total + s[key], 0);

const isUnfinished = (s: LiveSync) => s.settled === "waiting";

const mostUnfinished = (folder: Folder, syncs: LiveSync[]) =>
  Math.max(0, ...syncs.filter((s) => s.folder_id === folder.id).map((s) => s.files_waiting ?? 0));

export function latest(syncs: LiveSync[]): string | undefined {
  const times = syncs.flatMap((s) => (s.last_success ? [s.last_success] : []));
  return times.sort((a, b) => Date.parse(b) - Date.parse(a))[0];
}

function group(folders: Folder[], syncs: LiveSync[]): Failure[] {
  const byError = new Map<string, Failure>();
  for (const { id, label } of folders) {
    for (const s of syncs) {
      if (s.folder_id !== id || s.settled !== "failed" || !s.last_error) continue;
      const old = byError.get(s.last_error) ?? { error: s.last_error, ids: [], folders: [], devices: [] };
      byError.set(s.last_error, {
        ...old,
        ids: add(old.ids, id),
        folders: add(old.folders, label || id),
        devices: add(old.devices, s.device_id),
      });
    }
  }
  return [...byError.values()];
}

export function summarize(feed: Feed | null, folders: Folder[]): SyncSummary {
  if (!feed) return NOTHING;
  const active = folders.filter((f) => !f.paused);
  const syncs = feed.syncs.filter((s) => active.some((f) => f.id === s.folder_id));
  const running = syncs.filter((s) => s.working);
  const failures = group(active, syncs);
  const portError = feed.port?.open === false ? feed.port.error : undefined;
  const waiting = active.filter((f) => {
    const mine = syncs.filter((s) => s.folder_id === f.id);
    const nothingYet = mine.every((s) => s.settled === "idle" && s.state === "idle");
    return f.direction !== "sendonly" && nothingYet && mine.some(neverMet);
  }).length;
  const unready = syncs.filter(isUnfinished);
  const unfinished = active.reduce((total, f) => total + mostUnfinished(f, unready), 0);

  let kind: SyncKind = "quiet";
  if (portError) kind = "stopped";
  else if (running.length > 0) kind = "syncing";
  else if (failures.length > 0) kind = "failed";
  else if (syncs.some(isChecking)) kind = "checking";
  else if (unready.length > 0) kind = "unfinished";
  else if (waiting > 0) kind = "waiting";
  else if (syncs.some((s) => s.settled === "up_to_date")) kind = "up_to_date";

  return {
    kind,
    portError,
    failures,
    filesLeft: sum(running, "files_left"),
    bytesLeft: sum(running, "bytes_left"),
    bytesPerSecond: sum(running, "bytes_per_second"),
    waiting,
    unfinished,
    unfinishedName: unready[0]?.waiting_for ?? "",
    lastSuccess: latest(syncs),
  };
}
