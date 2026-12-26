import { useRef, useState, type FormEvent } from "react";
import { api, errorMessage } from "../../lib/api";
import type { Result } from "./result";

export function useVersions() {
  const [folderId, setFolderId] = useState("");
  const [path, setPath] = useState("");
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<Result | null>(null);
  const [asked, setAsked] = useState(false);
  const lookup = useRef(0);
  const relPath = path.trim();
  const ready = folderId !== "" && relPath !== "";

  function chooseFolder(id: string) {
    if (id === folderId) return;
    lookup.current += 1;
    setFolderId(id);
    setResult(null);
    setBusy(false);
  }

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (!ready || busy) return;
    const mine = ++lookup.current;
    setAsked(true);
    setBusy(true);
    setResult((r) => (r && "error" in r ? null : r));
    const answer = await api.versions(folderId, relPath).then(
      (list): Result => {
        list.sort((a, b) => b.stamp.localeCompare(a.stamp));
        return { path: relPath, list };
      },
      (err: unknown): Result => ({ error: errorMessage(err) }),
    );
    if (mine !== lookup.current) return;
    setResult(answer);
    setBusy(false);
  }

  return { folderId, chooseFolder, path, setPath, busy, ready, asked, result, submit };
}

export type VersionSearch = ReturnType<typeof useVersions>;
