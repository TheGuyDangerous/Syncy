import type { ReactNode } from "react";
import { Icon, type IconName } from "../Icon";

export function EmptyRow({
  icon,
  title,
  hint,
  action,
}: {
  icon: IconName;
  title: string;
  hint?: ReactNode;
  action?: ReactNode;
}) {
  return (
    <div className="empty-row">
      <Icon name={icon} size={20} />
      <div>
        <p className="empty-row-title">{title}</p>
        {hint ? <p className="empty-row-hint">{hint}</p> : null}
      </div>
      {action}
    </div>
  );
}
