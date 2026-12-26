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
  busy?: boolean;
  returnFocusRef: RefObject<HTMLElement | null>;
  children: ReactNode;
}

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
