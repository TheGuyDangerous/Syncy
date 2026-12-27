import { useState } from "react";
import type { Problem } from "../../components/Notice";
import { api, errorMessage } from "../../lib/api";
import { fileName } from "./words";

interface Restored {
  title: string;
  kept: string;
}

export function useRestore(folderId: string, path: string, reload: () => void) {
  const [running, setRunning] = useState<string | null>(null);
  const [restored, setRestored] = useState<Restored | null>(null);
  const [problem, setProblem] = useState<Problem | null>(null);

  async function restore(stamp: string, title: string) {
    if (running) return;
    setRunning(stamp);
    setProblem(null);
    try {
      const { kept } = await api.restoreVersion(folderId, path, stamp);
      setRestored({ title, kept });
    } catch (e) {
      setProblem({ title: `Couldn't restore ${fileName(path)}`, message: errorMessage(e) });
    }
    setRunning(null);
    reload();
  }

  return { running, restored, problem, restore };
}

export type Restore = ReturnType<typeof useRestore>;
