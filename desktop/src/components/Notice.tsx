import type { ReactNode } from "react";
import { Icon, type IconName } from "./Icon";

/** What went wrong when the user did something: the props of a danger Notice. */
export interface Problem {
  title: string;
  message: string;
}

/**
 * A message that stays until its cause is gone. "danger": the title says what
 * failed, the message gives the reason. "info": something to look at.
 */
export function Notice({
  tone = "danger",
  icon = "alert",
  title,
  message,
  onRetry,
  action,
}: {
  tone?: "danger" | "info";
  icon?: IconName;
  title?: string;
  message?: string;
  onRetry?: () => void;
  action?: ReactNode;
}) {
  return (
    <div className={`notice notice--${tone}`} role={tone === "danger" ? "alert" : undefined}>
      <Icon name={icon} size={18} />
      <div className="notice-text">
        {title ? <p className="notice-title">{title}</p> : null}
        {message ? <p className={title ? "notice-message" : undefined}>{message}</p> : null}
      </div>
      {onRetry ? (
        <button type="button" className="btn btn--ghost btn--sm" onClick={onRetry}>
          Retry
        </button>
      ) : null}
      {action}
    </div>
  );
}

/** `what` could not be loaded. While older data is still on screen it is `stale`. */
export function LoadError({
  what,
  stale,
  message,
  onRetry,
}: {
  what: string;
  stale: boolean;
  message: string | null;
  onRetry: () => void;
}) {
  if (!message) return null;
  return (
    <Notice
      title={`Couldn't ${stale ? "refresh" : "load"} ${what}`}
      message={message}
      onRetry={onRetry}
    />
  );
}
