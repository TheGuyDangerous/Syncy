import type { ReactNode } from "react";

/** A page in the panel: a header that stays on top, and one column of content. */
export function Screen({
  title,
  lead,
  size,
  actions,
  children,
}: {
  title: string;
  /** One or two sentences right under the title. */
  lead?: ReactNode;
  /** "large" when the title itself is the message, as on the Dashboard. */
  size?: "large";
  actions?: ReactNode;
  children?: ReactNode;
}) {
  return (
    <>
      <header className="head" data-tauri-drag-region="deep">
        <div className="head-inner">
          <h1 className={size === "large" ? "head-title head-title--large" : "head-title"} tabIndex={-1}>
            {title}
          </h1>
          {actions ? <div className="head-actions">{actions}</div> : null}
        </div>
      </header>
      <div className="body">
        {lead ? <p className="lead">{lead}</p> : null}
        {children}
      </div>
    </>
  );
}
