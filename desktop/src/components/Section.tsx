import { useId, type ReactNode } from "react";

/** A titled block of a page. `note` is a count, `action` a link button on the right. */
export function Section({
  title,
  note,
  action,
  children,
}: {
  title?: ReactNode;
  note?: ReactNode;
  action?: ReactNode;
  children: ReactNode;
}) {
  const id = useId();
  return (
    <section className="section" aria-labelledby={title ? id : undefined}>
      {title || note || action ? (
        <header className="section-head">
          {title ? (
            <h2 id={id} className="section-title">
              {title}
            </h2>
          ) : null}
          {note ? <span className="section-note">{note}</span> : null}
          {action ? <div className="section-action">{action}</div> : null}
        </header>
      ) : null}
      {children}
    </section>
  );
}
