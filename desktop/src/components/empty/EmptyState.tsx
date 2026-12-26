import type { ReactNode } from "react";
import { Icon, type IconName } from "../Icon";

type Picture = { icon: IconName; art?: never } | { icon?: never; art: ReactNode };

export function EmptyState({
  icon,
  art,
  title,
  hint,
  action,
}: Picture & {
  title: string;
  hint: ReactNode;
  action?: ReactNode;
}) {
  return (
    <div className="empty">
      <div className="empty-art">
        {icon ? (
          <span className="empty-tile">
            <Icon name={icon} size={40} />
          </span>
        ) : (
          art
        )}
      </div>
      <p className="empty-title">{title}</p>
      <p className="empty-hint">{hint}</p>
      <div className="empty-action">{action}</div>
    </div>
  );
}
