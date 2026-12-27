import { invoke } from "@tauri-apps/api/core";
import { fetch as tauriFetch } from "@tauri-apps/plugin-http";
import { reportEngine } from "./engine";
import type { Peer, Port, Sync } from "./feed";
import { shareAnswer } from "./shareAnswer";

export interface Status {
  device_id: string;
  folders: number;
  devices: number;
  sync_port?: Port;
  syncs?: Sync[];
  peers?: Peer[];
  unwatched?: Unwatched[];
}

export interface Unwatched {
  folder_id: string;
  reason: string;
}

export interface SyncResult {
  finished: boolean;
  unreachable: string[];
}

export type Direction = "sendreceive" | "sendonly" | "receiveonly";

export interface Folder {
  id: string;
  label: string;
  path: string;
  direction: Direction;
  paused: boolean;
  added_at: string;
}

export interface Device {
  id: string;
  name: string;
  trusted: boolean;
  pending_outgoing?: boolean;
  endpoints?: string[];
  last_seen: string;
  added_at: string;
}

export interface Invite {
  code: string;
}

export interface FriendRequest {
  from_id: string;
  name: string;
  endpoints?: string[];
  created_at: string;
}

export interface AddFriendResult {
  device: Device;
  delivered: boolean;
}

export interface SharedFolder {
  id: string;
  label?: string;
}

export interface AcceptFriendResult {
  device: Device;
  notified: boolean;
}

export interface DiscoverySettings {
  local: boolean;
  internet: boolean;
}

export interface Conflict {
  folder_id: string;
  path: string;
}

export interface FileVersion {
  stamp: string;
  path: string;
  mod_time: string;
  size: number;
}

export type HistoryKind = "sync" | "received" | "conflict" | "restored" | "error";

export interface HistoryEntry {
  id: number;
  time: string;
  kind: HistoryKind;
  folder_id?: string;
  folder?: string;
  device_id?: string;
  device?: string;
  path?: string;
  files?: number;
  error?: string;
}

export interface LogLine {
  id: number;
  time: string;
  level: string;
  message: string;
  detail?: string;
}

export interface VersionedFile {
  path: string;
  versions: number;
  missing: boolean;
}

export interface NewFolder {
  id: string;
  path: string;
  label?: string;
  direction?: Direction;
  paused?: boolean;
}

export type FolderEdit = Partial<Pick<Folder, "label" | "direction" | "paused">>;

export type AiKind =
  | "openai"
  | "anthropic"
  | "gemini"
  | "openrouter"
  | "ollama"
  | "lmstudio"
  | "custom";

export interface AiConfigView {
  enabled: boolean;
  kind: AiKind;
  base_url: string;
  model: string;
  has_api_key: boolean;
}

export interface AiConfigInput {
  enabled: boolean;
  kind: AiKind;
  base_url: string;
  model: string;
  api_key: string;
}

export interface ConflictDetails {
  folder: string;
  path: string;
  local_device?: string;
  remote_device?: string;
  local_modified?: string;
  remote_modified?: string;
  local_size?: number;
  remote_size?: number;
}

export class ApiError extends Error {
  status?: number;
  unreachable: boolean;
  constructor(message: string, status?: number, unreachable = false) {
    super(message);
    this.status = status;
    this.unreachable = unreachable;
  }
}

interface DaemonInfo {
  base_url: string;
  token: string;
}

let daemon: Promise<DaemonInfo> | null = null;

function daemonInfo(): Promise<DaemonInfo> {
  if (!daemon) {
    daemon = invoke<DaemonInfo>("daemon_info").catch((e: unknown) => {
      daemon = null;
      throw e;
    });
  }
  return daemon;
}

const OFFLINE =
  "Can't reach the sync engine. It may still be starting. Try again in a moment.";

function unreachable(): ApiError {
  reportEngine(false);
  return new ApiError(OFFLINE, undefined, true);
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let info: DaemonInfo;
  try {
    info = await daemonInfo();
  } catch {
    throw unreachable();
  }
  let res: Response;
  try {
    res = await tauriFetch(info.base_url + path, {
      ...init,
      headers: {
        Authorization: `Bearer ${info.token}`,
        ...(init?.body != null ? { "Content-Type": "application/json" } : {}),
      },
    });
  } catch {
    throw unreachable();
  }
  reportEngine(true);
  if (!res.ok) {
    const body = await res.text().catch(() => "");
    let msg = body.trim();
    try {
      const parsed = JSON.parse(msg) as { error?: unknown };
      if (typeof parsed?.error === "string" && parsed.error) msg = parsed.error;
    } catch {}
    throw new ApiError(msg || `The engine returned an error (${res.status}).`, res.status);
  }
  const text = await res.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

export async function openEvents(signal: AbortSignal): Promise<ReadableStream<Uint8Array>> {
  const { base_url, token } = await daemonInfo();
  const res = await tauriFetch(`${base_url}/events`, {
    headers: { Authorization: `Bearer ${token}` },
    signal,
  });
  if (res.ok && res.body) return res.body;
  await res.body?.cancel();
  throw new ApiError(`The engine sends no events (${res.status}).`, res.status);
}

async function requestList<T>(path: string): Promise<T[]> {
  return (await request<T[] | null>(path)) ?? [];
}

interface RawVersion extends Partial<FileVersion> {
  Stamp?: string;
  Path?: string;
  ModTime?: string;
  Size?: number;
}

function toVersion(v: RawVersion): FileVersion {
  return {
    stamp: v.stamp ?? v.Stamp ?? "",
    path: v.path ?? v.Path ?? "",
    mod_time: v.mod_time ?? v.ModTime ?? "",
    size: v.size ?? v.Size ?? 0,
  };
}

const conflicts = shareAnswer(() => requestList<Conflict>("/conflicts"), 10_000);

export const api = {
  status: () => request<Status>("/status"),
  syncNow: () => request<SyncResult>("/sync", { method: "POST" }),
  folders: () => requestList<Folder>("/folders"),
  addFolder: async (folder: NewFolder) => {
    await request<void>("/folders", { method: "POST", body: JSON.stringify(folder) });
    conflicts.forget();
  },
  editFolder: (id: string, edit: FolderEdit) =>
    request<Folder>(`/folders/${encodeURIComponent(id)}`, {
      method: "PATCH",
      body: JSON.stringify(edit),
    }),
  removeFolder: async (id: string) => {
    await request<void>(`/folders/${encodeURIComponent(id)}`, { method: "DELETE" });
    conflicts.forget();
  },
  confirmFolder: (id: string) =>
    request<void>(`/folders/${encodeURIComponent(id)}/confirm`, { method: "POST" }),
  devices: () => requestList<Device>("/devices"),
  unpairDevice: (id: string) =>
    request<void>(`/devices/${encodeURIComponent(id)}`, { method: "DELETE" }),
  invite: () => request<Invite>("/invite"),
  addFriend: (code: string) =>
    request<AddFriendResult>("/friends", { method: "POST", body: JSON.stringify({ code }) }),
  friendFolders: (id: string) =>
    requestList<SharedFolder>(`/friends/${encodeURIComponent(id)}/folders`),
  friendRequests: () => requestList<FriendRequest>("/friend-requests"),
  acceptFriendRequest: (id: string) =>
    request<AcceptFriendResult>(`/friend-requests/${encodeURIComponent(id)}/accept`, {
      method: "POST",
    }),
  rejectFriendRequest: (id: string) =>
    request<void>(`/friend-requests/${encodeURIComponent(id)}/reject`, { method: "POST" }),
  discovery: () => request<DiscoverySettings>("/settings/discovery"),
  saveDiscovery: (settings: DiscoverySettings) =>
    request<DiscoverySettings>("/settings/discovery", {
      method: "PUT",
      body: JSON.stringify(settings),
    }),
  conflicts: conflicts.get,
  versions: async (folderId: string, relPath: string) =>
    (
      await requestList<RawVersion>(
        `/folders/${encodeURIComponent(folderId)}/versions?path=${encodeURIComponent(relPath)}`,
      )
    ).map(toVersion),
  history: (kind: string, before = "") =>
    requestList<HistoryEntry>(`/history?kind=${kind}&before=${before}`),
  logs: (level: string, before = "") =>
    requestList<LogLine>(`/logs?level=${level}&before=${before}`),
  versionedFiles: (folderId: string) =>
    requestList<VersionedFile>(`/folders/${encodeURIComponent(folderId)}/versions`),
  restoreVersion: (folderId: string, path: string, stamp: string) =>
    request<{ kept: string }>(`/folders/${encodeURIComponent(folderId)}/versions/restore`, {
      method: "POST",
      body: JSON.stringify({ path, stamp }),
    }),
  aiConfig: () => request<AiConfigView>("/ai"),
  saveAiConfig: (cfg: AiConfigInput) =>
    request<AiConfigView>("/ai", { method: "PUT", body: JSON.stringify(cfg) }),
  testAi: (cfg: AiConfigInput) =>
    request<{ ok: boolean }>("/ai/test", { method: "POST", body: JSON.stringify(cfg) }),
  explainConflict: (details: ConflictDetails) =>
    request<{ text: string }>("/ai/explain-conflict", {
      method: "POST",
      body: JSON.stringify(details),
    }),
  analyzeLogs: (logs: string) =>
    request<{ text: string }>("/ai/analyze-logs", { method: "POST", body: JSON.stringify({ logs }) }),
};

export function errorMessage(e: unknown): string {
  if (e instanceof Error) return e.message;
  return String(e);
}
