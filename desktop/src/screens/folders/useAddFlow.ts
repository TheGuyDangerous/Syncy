import { useEffect, useRef, useState } from "react";
import type { Problem } from "../../components/Notice";
import { errorMessage } from "../../lib/api";
import { pickFolder } from "./paths";

export function useAddFlow(
  autoOpen: boolean,
  setProblem: (problem: Problem | null) => void,
) {
  const [picked, setPicked] = useState<string | null>(null);
  const [byPath, setByPath] = useState(false);
  const picking = useRef(false);
  const addButton = useRef<HTMLButtonElement>(null);
  const opener = useRef<HTMLButtonElement>(null);

  async function choose(from: HTMLButtonElement | null) {
    if (picking.current) return;
    picking.current = true;
    opener.current = from;
    setProblem(null);
    try {
      const dir = await pickFolder();
      if (dir) setPicked(dir);
    } catch (e) {
      setProblem({ title: "Couldn't open the folder picker", message: errorMessage(e) });
    } finally {
      picking.current = false;
    }
  }

  const opened = useRef(false);
  useEffect(() => {
    if (!autoOpen || opened.current) return;
    opened.current = true;
    void choose(addButton.current);
  }, [autoOpen]);

  function typePath(from: HTMLButtonElement) {
    opener.current = from;
    setByPath(true);
  }

  function close() {
    setPicked(null);
    setByPath(false);
  }

  return { picked, byPath, addButton, opener, choose, typePath, close };
}
