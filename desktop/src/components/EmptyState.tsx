import type { ReactNode } from "react";
import { Icon, type IconName } from "./Icon";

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
      {action}
    </div>
  );
}
