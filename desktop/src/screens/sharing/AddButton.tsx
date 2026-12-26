import { useLayoutEffect, useRef, useState } from "react";
import { open } from "@tauri-apps/plugin-dialog";
import { BusyLabel } from "../../components/BusyLabel";
import type { Problem } from "../../components/Notice";
import { useToast } from "../../components/Toast";
import { api, errorMessage, type SharedFolder } from "../../lib/api";

export function AddButton({
  folder,
  onProblem,
  onAdded,
}: {
  folder: SharedFolder;
  onProblem: (problem: Problem | null) => void;
  onAdded: () => void;
}) {
  const label = folder.label || folder.id;
  const toast = useToast();
  const [adding, setAdding] = useState(false);
  const choosing = useRef(false);
  const button = useRef<HTMLButtonElement>(null);

  useLayoutEffect(() => {
    const el = button.current;
    return () => {
      if (!el || el !== document.activeElement) return;
      const all = [...(el.closest("section")?.querySelectorAll("button") ?? [])];
      (all[all.indexOf(el) + 1] ?? all[0]).focus();
    };
  }, []);

  async function add() {
    if (choosing.current || adding) return;
    onProblem(null);
    choosing.current = true;
    let path: string | null;
    try {
      path = await open({
        directory: true,
        multiple: false,
        title: `Choose where to keep ${label}`,
      });
    } catch (e) {
      onProblem({ title: "Couldn't open the folder picker", message: errorMessage(e) });
      return;
    } finally {
      choosing.current = false;
    }
    if (typeof path !== "string") return;
    setAdding(true);
    try {
      await api.addFolder({ id: folder.id, path, label, direction: "sendreceive" });
    } catch (e) {
      setAdding(false);
      onProblem({ title: `Couldn't add ${label}`, message: errorMessage(e) });
      return;
    }
    toast(`Added ${label}`);
    onAdded();
  }

  return (
    <button
      ref={button}
      type="button"
      className="btn btn--sm"
      aria-disabled={adding || undefined}
      onClick={() => void add()}
    >
      <BusyLabel busy={adding} idle="Add to this device…" working="Adding…" />
    </button>
  );
}
