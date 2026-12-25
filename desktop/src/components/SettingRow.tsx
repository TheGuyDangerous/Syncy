import type { ReactNode } from "react";
import { Icon } from "./Icon";

/** A filled block for settings and facts. */
export function Group({ children }: { children: ReactNode }) {
  return <div className="group">{children}</div>;
}

/**
 * One line of a Group: a name with an optional explanation, and on the right a
 * `value` or a `control`. With `onOpen` the whole line is a button.
 */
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
  /** Id for the hint, for the `describedBy` of the control. */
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
