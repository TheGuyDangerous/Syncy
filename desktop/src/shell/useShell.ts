import { invoke } from "@tauri-apps/api/core";
import { api } from "../lib/api";
import { resetEngine, useEngine, type EngineState } from "../lib/engine";
import { useApi, useRefresh } from "../lib/useApi";

export interface Shell {
  engine: EngineState;
  deviceId?: string;
  conflicts: number;
  requests: number;
  known: boolean;
  busy: boolean;
  retry: () => void;
}

async function loadShell() {
  const [status, conflicts, requests] = await Promise.all([
    api.status(),
    api.conflicts(),
    api.friendRequests().then((list) => list.length, () => null),
  ]);
  return { deviceId: status.device_id, conflicts: conflicts.length, requests };
}

export function useShell(): Shell {
  const engine = useEngine();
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
    busy,
    retry: () => void retry(),
  };
}
