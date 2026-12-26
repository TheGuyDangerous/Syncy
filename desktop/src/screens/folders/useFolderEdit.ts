import { useEffect, useRef, useState } from "react";
import type { Problem } from "../../components/Notice";
import { useToast } from "../../components/Toast";
import { api, errorMessage, type Folder } from "../../lib/api";
import type { ApiResult } from "../../lib/useApi";
import { showFolder } from "./showFolder";

export function useFolderEdit(
  { data, reload }: ApiResult<Folder[]>,
  setProblem: (problem: Problem | null) => void,
) {
  const toast = useToast();
  const [changed, setChanged] = useState<Record<string, Folder>>({});
  const [editing, setEditing] = useState<Folder | null>(null);
  const opener = useRef<HTMLButtonElement>(null);
  const busy = useRef(new Set<string>());

  useEffect(() => setChanged({}), [data]);

  function accept(folder: Folder, message: string) {
    setChanged((all) => ({ ...all, [folder.id]: folder }));
    toast(`${message} ${folder.label || folder.id}`);
    reload();
  }

  async function setPaused(folder: Folder, paused: boolean) {
    if (busy.current.has(folder.id)) return;
    busy.current.add(folder.id);
    setProblem(null);
    try {
      accept(await api.editFolder(folder.id, { paused }), paused ? "Paused" : "Resumed");
    } catch (e) {
      const title = `Couldn't ${paused ? "pause" : "resume"} ${folder.label || folder.id}`;
      setProblem({ title, message: errorMessage(e) });
    } finally {
      busy.current.delete(folder.id);
    }
  }

  async function show(folder: Folder) {
    setProblem(null);
    try {
      await showFolder(folder.path);
    } catch (e) {
      const title = `Couldn't show ${folder.label || folder.id}`;
      setProblem({ title, message: errorMessage(e) });
    }
  }

  function open(folder: Folder, from: HTMLButtonElement) {
    opener.current = from;
    setEditing(folder);
  }

  function saved(folder: Folder) {
    setEditing(null);
    accept(folder, "Saved");
  }

  return {
    editing,
    opener,
    latest: (folder: Folder) => changed[folder.id] ?? folder,
    setPaused,
    show,
    open,
    close: () => setEditing(null),
    saved,
  };
}

export type FolderEditing = ReturnType<typeof useFolderEdit>;
