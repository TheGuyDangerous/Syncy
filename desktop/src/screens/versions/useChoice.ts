import { useState } from "react";
import type { Folder } from "../../lib/api";

export function useChoice(folders: Folder[] | null) {
  const [chosen, setChosen] = useState("");
  const [query, setQuery] = useState("");
  const [path, setPath] = useState<string | null>(null);

  function chooseFolder(id: string) {
    if (id === chosen) return;
    setChosen(id);
    setQuery("");
  }

  function back() {
    document.querySelector<HTMLElement>("h1")?.focus();
    setPath(null);
  }

  return {
    folderId: chosen || (folders?.length === 1 ? folders[0].id : ""),
    touched: chosen !== "",
    chooseFolder,
    query,
    setQuery,
    path,
    openFile: setPath,
    back,
  };
}

export type Choice = ReturnType<typeof useChoice>;
