import { invoke } from "@tauri-apps/api/core";
import { api, type Folder } from "../lib/api";
import { resetEngine, useEngine, type EngineState } from "../lib/engine";
import { askStatus, useFeed } from "../lib/events";
import { summarize, type SyncSummary } from "../lib/syncSummary";
import { useApi, useRefresh } from "../lib/useApi";

export interface Shell {
  engine: EngineState;
  deviceId?: string;
  conflicts: number;
  requests: number;
  known: boolean;
  sync: SyncSummary;
  busy: boolean;
  retry: () => void;
}

async function loadShell() {
  const [status, conflicts, requests, folders] = await Promise.all([
    askStatus(),
    api.conflicts(),
    api.friendRequests().then((list) => list.length, () => null),
    api.folders().catch((): Folder[] => []),
  ]);
  return { deviceId: status.device_id, conflicts: conflicts.length, requests, folders };
}

export function useShell(): Shell {
  const engine = useEngine();
  const feed = useFeed();
  const shell = useApi(loadShell, "shell");
  const { data, error, busy, reload } = shell;
  const starting = !data || engine === "connecting";
  useRefresh(shell, starting ? 1500 : engine === "offline" ? 5000 : 15000);

  async function retry() {
    await invoke("start_engine").catch(() => {});
    resetEngine();
    reload();
  }

  return {
    engine,
    deviceId: data?.deviceId,
    conflicts: data?.conflicts ?? 0,
    requests: data?.requests ?? 0,
    known: !error && typeof data?.requests === "number",
    sync: summarize(feed, data?.folders ?? []),
    busy,
    retry: () => void retry(),
  };
}
