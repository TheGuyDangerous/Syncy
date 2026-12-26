import { useLayoutEffect, useRef, type KeyboardEvent, type MouseEvent, type ReactNode } from "react";
import { BusyLabel } from "./BusyLabel";
import { Icon, type IconName } from "./Icon";

export function List({ label, children }: { label?: string; children: ReactNode }) {
  return (
    <ul className="list" aria-label={label}>
      {children}
    </ul>
  );
}

function tooltipWhenCut(e: MouseEvent<HTMLElement>) {
  const el = e.currentTarget;
  if (el.scrollWidth > el.clientWidth) el.title = el.textContent ?? "";
  else el.removeAttribute("title");
}

export function Row({
  icon,
  title,
  suffix,
  badges,
  detail,
  meta,
  actions,
  below,
}: {
  icon: IconName;
  title: string;
  suffix?: string;
  badges?: ReactNode;
  detail?: ReactNode | ReactNode[];
  meta?: ReactNode;
  actions?: ReactNode;
  below?: ReactNode;
}) {
  const ref = useRef<HTMLLIElement>(null);
  const lines = (Array.isArray(detail) ? detail : [detail]).filter(Boolean) as ReactNode[];

  useLayoutEffect(() => {
    const row = ref.current;
    return () => {
      if (!row || !row.contains(document.activeElement)) return;
      const next = row.nextElementSibling?.querySelector<HTMLElement>(".icon-btn");
      (next ?? document.querySelector<HTMLElement>("h1"))?.focus();
    };
  }, []);

  return (
    <li className="row" ref={ref}>
      <Icon name={icon} size={20} />
      <div className="row-body">
        <p className="row-title">
          <span className="row-name" onMouseEnter={tooltipWhenCut}>
            <bdi>{title}</bdi>
          </span>
          {suffix ? <span className="row-suffix">{suffix}</span> : null}
          {badges}
        </p>
        {lines.map((line, i) => (
          <div key={i} className="row-sub">
            {typeof line === "string" ? <bdi>{line}</bdi> : line}
          </div>
        ))}
      </div>
      {meta || actions ? (
        <div className="row-end">
          {meta ? <span className="row-meta">{meta}</span> : null}
          {actions}
        </div>
      ) : null}
      {below ? <div className="row-below">{below}</div> : null}
    </li>
  );
}

export function RowConfirm({
  question,
  confirmLabel,
  busyLabel,
  busy,
  onConfirm,
  onCancel,
}: {
  question: string;
  confirmLabel: string;
  busyLabel: string;
  busy: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}) {
  const root = useRef<HTMLDivElement>(null);
  const cancel = useRef<HTMLButtonElement>(null);

  useLayoutEffect(() => {
    const el = root.current;
    const opener = el?.closest("li")?.querySelector<HTMLElement>("[aria-expanded]");
    cancel.current?.focus();
    return () => {
      if (el?.contains(document.activeElement)) opener?.focus();
    };
  }, []);

  function onKeyDown(e: KeyboardEvent) {
    if (e.key !== "Escape") return;
    e.preventDefault();
    e.stopPropagation();
    if (!busy) onCancel();
  }

  return (
    <div className="confirm" role="group" aria-label={question} ref={root} onKeyDown={onKeyDown}>
      <p className="confirm-question">{question}</p>
      <button
        ref={cancel}
        type="button"
        className="btn btn--ghost btn--sm"
        onClick={onCancel}
        disabled={busy}
      >
        Cancel
      </button>
      <button
        type="button"
        className="btn btn--danger btn--sm"
        aria-disabled={busy || undefined}
        onClick={(e) => {
          e.currentTarget.focus();
          if (!busy) onConfirm();
        }}
      >
        <BusyLabel busy={busy} idle={confirmLabel} working={busyLabel} />
      </button>
    </div>
  );
}
