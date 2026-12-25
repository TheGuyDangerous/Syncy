import { useLayoutEffect, useRef, type KeyboardEvent, type MouseEvent, type ReactNode } from "react";
import { BusyLabel } from "./BusyLabel";
import { Icon, type IconName } from "./Icon";

export function List({ label, children }: { label?: string; children: ReactNode }) {
  return (
    <ul className="rows list" aria-label={label}>
      {children}
    </ul>
  );
}

/** Shows the whole text as a tooltip, but only when it is cut off. */
function tooltipWhenCut(e: MouseEvent<HTMLElement>) {
  const el = e.currentTarget;
  if (el.scrollWidth > el.clientWidth) el.title = el.textContent ?? "";
  else el.removeAttribute("title");
}

/**
 * One line of a list: icon, name, one or more detail lines, and on the right a
 * short state (`meta`) and buttons (`actions`). `below` opens under the text over
 * the full width, for a RowConfirm or an answer.
 */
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
  /** Words after the name that must stay readable when a long name is cut. */
  suffix?: string;
  badges?: ReactNode;
  /** An array gives one line per entry. */
  detail?: ReactNode | ReactNode[];
  meta?: ReactNode;
  actions?: ReactNode;
  below?: ReactNode;
}) {
  const ref = useRef<HTMLLIElement>(null);
  const lines = (Array.isArray(detail) ? detail : [detail]).filter(Boolean) as ReactNode[];

  // When the row that has the focus goes away, the focus moves to the button of
  // the next row, or to the page title. It must not fall off the page.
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

/**
 * The question before something is removed. It goes in a Row's `below`, while the
 * button that opened it stays in place with `aria-expanded`. Focus starts on
 * Cancel and goes back to that button.
 */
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
      {/* Not `disabled` while busy: that would drop the focus. And WebKit does not
          focus a button on a click, so there it has to be done here. */}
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
