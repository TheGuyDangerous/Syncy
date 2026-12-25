import {
  useId,
  useLayoutEffect,
  useRef,
  type KeyboardEvent,
  type ReactNode,
  type RefObject,
  type SyntheticEvent,
} from "react";
import { DialogTitleBar } from "./TitleBar";

interface DialogProps {
  title: string;
  onClose: () => void;
  /** While something runs, Escape does nothing. */
  busy?: boolean;
  /** The button that opened it. It gets the focus back. */
  returnFocusRef: RefObject<HTMLElement | null>;
  children: ReactNode;
}

/**
 * A modal dialog. The system's own <dialog> keeps the focus inside and the page
 * behind it out of reach. A click beside the box does not close it, because that
 * would throw away what was typed.
 *
 * Put the buttons in `<div className="form-actions">`; an element with
 * `form-actions-start` goes to the left edge.
 */
export function Dialog({ open, ...props }: DialogProps & { open: boolean }) {
  return open ? <OpenDialog {...props} /> : null;
}

function OpenDialog({ title, onClose, busy = false, returnFocusRef, children }: DialogProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const box = useRef<HTMLDivElement>(null);
  const titleId = useId();

  useLayoutEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    dialog.showModal();
    box.current
      ?.querySelector<HTMLElement>(
        "input:not(:disabled), textarea:not(:disabled), .select-trigger:not(:disabled)",
      )
      ?.focus();
    return () => {
      dialog.close();
      (returnFocusRef.current ?? document.querySelector<HTMLElement>("h1"))?.focus();
    };
  }, []);

  function dismiss() {
    if (!busy) onClose();
  }

  // Both are needed: the browser lets a second Escape through even when `cancel`
  // was prevented, but not when the key itself was.
  function onKeyDown(e: KeyboardEvent) {
    if (e.key !== "Escape" || e.defaultPrevented) return;
    e.preventDefault();
    dismiss();
  }

  function onCancel(e: SyntheticEvent) {
    if (e.target !== ref.current) return;
    e.preventDefault();
    dismiss();
  }

  return (
    <dialog
      ref={ref}
      className="dialog"
      aria-labelledby={titleId}
      onKeyDown={onKeyDown}
      onCancel={onCancel}
      onClose={() => {
        // Closed by the browser and not by us: keep our own state right.
        if (ref.current && !ref.current.open) onClose();
      }}
    >
      <div className="dialog-box" ref={box}>
        <h2 id={titleId} className="dialog-title">
          {title}
        </h2>
        {children}
      </div>
      <DialogTitleBar />
    </dialog>
  );
}
