import { useState, type RefObject } from "react";
import { api, errorMessage, type Folder, type NewFolder } from "../../lib/api";

export interface AddDialogProps {
  folders: Folder[] | null;
  onClose: () => void;
  onAdded: (name: string) => void;
  returnFocusRef: RefObject<HTMLElement | null>;
}

export function useAddFolder(onAdded: (name: string) => void) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function add(make: () => NewFolder | Promise<NewFolder>) {
    if (busy) return;
    setBusy(true);
    setError(null);
    try {
      const folder = await make();
      await api.addFolder(folder);
      onAdded(folder.label || folder.id);
    } catch (e) {
      setError(`Couldn't add this folder: ${errorMessage(e)}`);
      setBusy(false);
    }
  }

  return { busy, error, setError, add };
}
