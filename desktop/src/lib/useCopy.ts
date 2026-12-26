import { useEffect, useRef, useState, type RefObject } from "react";

const SHOW_MS = 1500;

async function write(text: string, source: HTMLElement | null): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {}
  if (source) window.getSelection()?.selectAllChildren(source);
  if (!document.execCommand("copy")) return false;
  window.getSelection()?.removeAllRanges();
  return true;
}

export function useCopy(
  text: string,
  source: RefObject<HTMLElement | null>,
  onFailed?: () => void,
) {
  const [copied, setCopied] = useState(false);
  const timer = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(timer.current), []);

  async function copy() {
    if (!(await write(text, source.current))) return onFailed?.();
    setCopied(true);
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setCopied(false), SHOW_MS);
  }

  return { copied, copy };
}
