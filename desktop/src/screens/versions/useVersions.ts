import { useState, type FormEvent } from "react";
import { api, errorMessage } from "../../lib/api";
import type { Result } from "./result";

export function useVersions() {
  const [folderId, setFolderId] = useState("");
  const [path, setPath] = useState("");
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<Result | null>(null);
  const relPath = path.trim();
  const ready = folderId !== "" && relPath !== "";

  function chooseFolder(id: string) {
    if (id === folderId) return;
    setFolderId(id);
    setResult(null);
  }

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (!ready || busy) return;
    setBusy(true);
    setResult((r) => (r && "error" in r ? null : r));
    try {
      const list = await api.versions(folderId, relPath);
      list.sort((a, b) => b.stamp.localeCompare(a.stamp));
      setResult({ path: relPath, list });
    } catch (err) {
      setResult({ error: errorMessage(err) });
    } finally {
      setBusy(false);
    }
  }

  return { folderId, chooseFolder, path, setPath, busy, ready, result, submit };
}

export type VersionSearch = ReturnType<typeof useVersions>;
