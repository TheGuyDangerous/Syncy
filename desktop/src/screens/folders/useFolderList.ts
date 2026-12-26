import { useEffect, useState } from "react";
import type { Problem } from "../../components/Notice";
import { useToast } from "../../components/Toast";
import { api, errorMessage, type Folder } from "../../lib/api";
import { useRefresh, type ApiResult } from "../../lib/useApi";

const REFRESH_MS = 15_000;

export function useFolderList(
  loaded: ApiResult<Folder[]>,
  dialogOpen: boolean,
  setProblem: (problem: Problem | null) => void,
) {
  const { data, reload } = loaded;
  const toast = useToast();
  const [confirmId, setConfirmId] = useState<string | null>(null);
  const [removing, setRemoving] = useState(false);
  const [removedId, setRemovedId] = useState<string | null>(null);

  useRefresh(loaded, REFRESH_MS, !dialogOpen && confirmId === null);

  useEffect(() => setRemovedId(null), [data]);

  function remove(folder: Folder) {
    const name = folder.label || folder.id;
    setRemoving(true);
    setProblem(null);
    api
      .removeFolder(folder.id)
      .then(() => {
        setRemovedId(folder.id);
        toast(`Stopped syncing ${name}. Files stay on disk.`);
        reload();
      })
      .catch((e: unknown) => {
        setProblem({ title: `Couldn't remove ${name}`, message: errorMessage(e) });
      })
      .finally(() => {
        setRemoving(false);
        setConfirmId(null);
      });
  }

  return {
    folders: data?.filter((f) => f.id !== removedId),
    confirmId,
    setConfirmId,
    removing,
    remove,
  };
}

export type FolderListState = ReturnType<typeof useFolderList>;
