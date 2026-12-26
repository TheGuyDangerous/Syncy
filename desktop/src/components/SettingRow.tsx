import type { ReactNode } from "react";
import { Icon } from "./Icon";

export function Group({ children }: { children: ReactNode }) {
  return <div className="group">{children}</div>;
}

export function SettingRow({
  title,
  hint,
  hintId,
  badge,
  value,
  onOpen,
  control,
}: {
  title: string;
  hint?: ReactNode;
  hintId?: string;
  badge?: ReactNode;
  value?: ReactNode;
  onOpen?: () => void;
  control?: ReactNode;
}) {
  const content = (
    <>
      <span className="setting-text">
        <span className="setting-name">
          {title}
          {badge}
        </span>
        {hint ? (
          <span className="setting-hint" id={hintId}>
            {hint}
          </span>
        ) : null}
      </span>
      {value !== undefined || onOpen ? (
        <span className="setting-value">
          {value}
          {onOpen ? <Icon name="chevron-right" size={14} /> : null}
        </span>
      ) : null}
      {control}
    </>
  );
  return onOpen ? (
    <button type="button" className="setting-row setting-row--open" onClick={onOpen}>
      {content}
    </button>
  ) : (
    <div className="setting-row">{content}</div>
  );
}
