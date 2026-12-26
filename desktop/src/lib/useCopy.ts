import { useEffect, useRef, useState, type RefObject } from "react";

const SHOW_MS = 1500;

function copyWithEvent(text: string): boolean {
  const put = (e: ClipboardEvent) => {
    e.preventDefault();
    e.clipboardData?.setData("text/plain", text);
  };
  document.addEventListener("copy", put);
  const copied = document.execCommand("copy");
  document.removeEventListener("copy", put);
  return copied;
}

async function write(text: string, source: HTMLElement | null): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {}
  if (source) window.getSelection()?.selectAllChildren(source);
  if (!copyWithEvent(text)) return false;
  window.getSelection()?.removeAllRanges();
  return true;
}

export function useCopy(
  text: string,
  source: RefObject<HTMLElement | null>,
  onDone?: (copied: boolean) => void,
) {
  const [copied, setCopied] = useState(false);
  const timer = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(timer.current), []);

  async function copy() {
    const worked = await write(text, source.current);
    onDone?.(worked);
    if (!worked) return;
    setCopied(true);
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setCopied(false), SHOW_MS);
  }

  return { copied, copy };
}
