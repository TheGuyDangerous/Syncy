import type { ReactNode } from "react";
import { Icon, type IconName } from "./Icon";

/** Nothing here yet. "small" is for when that is fine and nothing has to be done. */
export function EmptyState({
  icon,
  title,
  hint,
  action,
  size,
}: {
  icon: IconName;
  title: string;
  hint?: ReactNode;
  action?: ReactNode;
  size?: "small";
}) {
  return (
    <div className={size === "small" ? "empty empty--small" : "empty"}>
      <Icon name={icon} size={size === "small" ? 20 : 24} />
      <div className="empty-text">
        <p className="empty-title">{title}</p>
        {hint ? <p className="empty-hint">{hint}</p> : null}
      </div>
      {action ? <div className="empty-action">{action}</div> : null}
    </div>
  );
}
