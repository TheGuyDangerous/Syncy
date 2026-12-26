import { useEffect, useRef, useState, type FocusEvent, type PointerEvent } from "react";

const REST_MS = 350;
const LEAVE_MS = 150;

export function usePopover() {
  const [open, setOpen] = useState(false);
  const anchor = useRef<HTMLButtonElement>(null);
  const timer = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(timer.current), []);

  function change(next: boolean, ms = 0) {
    window.clearTimeout(timer.current);
    if (ms === 0) setOpen(next);
    else timer.current = window.setTimeout(() => setOpen(next), ms);
  }

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== "Escape") return;
      if (document.activeElement?.closest(".popover")) anchor.current?.focus();
      change(false);
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [open]);

  return {
    open,
    anchor,
    close: () => change(false),
    handlers: {
      onPointerEnter: (e: PointerEvent) => {
        if (e.pointerType !== "touch") change(true, REST_MS);
      },
      onPointerLeave: () => change(false, LEAVE_MS),
      onFocus: (e: FocusEvent) => {
        if (e.target.matches(":focus-visible")) change(true);
      },
      onBlur: (e: FocusEvent) => {
        if (!e.currentTarget.contains(e.relatedTarget)) change(false);
      },
    },
  };
}
