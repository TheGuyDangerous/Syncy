import { api } from "../lib/api";
import { useEngine, type EngineState } from "../lib/engine";
import { useApi, useRefresh } from "../lib/useApi";

export interface Shell {
  engine: EngineState;
  deviceId?: string;
  conflicts: number;
  requests: number;
  busy: boolean;
  retry: () => void;
}

async function loadShell() {
  const [status, conflicts, requests] = await Promise.all([
    api.status(),
    api.conflicts(),
    api.friendRequests().then((list) => list.length, () => 0),
  ]);
  return { deviceId: status.device_id, conflicts: conflicts.length, requests };
}

export function useShell(): Shell {
  const engine = useEngine();
  const shell = useApi(loadShell, "shell");
  useRefresh(shell, !shell.data ? 1500 : engine === "offline" ? 5000 : 15000);
  return {
    engine,
    deviceId: shell.data?.deviceId,
    conflicts: shell.data?.conflicts ?? 0,
    requests: shell.data?.requests ?? 0,
    busy: shell.busy,
    retry: shell.reload,
  };
}
