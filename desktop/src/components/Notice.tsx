import { useLayoutEffect, useRef, useState, type ReactNode } from "react";
import type { ApiResult } from "../lib/useApi";
import { BusyLabel } from "./BusyLabel";
import { Icon, type IconName } from "./Icon";

/** What went wrong when the user did something: the props of a danger Notice. */
export interface Problem {
  title: string;
  message: string;
}

/** `answers` changes when the retry has ended, also when it failed again. */
type Retry = Pick<ApiResult<unknown>, "reload" | "answers">;

/**
 * A message that stays until its cause is gone. "danger": the title says what
 * failed, the message gives the reason. "info": something to look at.
 */
export function Notice({
  tone = "danger",
  icon = "alert",
  title,
  message,
  retry,
  action,
}: {
  tone?: "danger" | "info";
  icon?: IconName;
  title?: string;
  message?: ReactNode;
  retry?: Retry;
  action?: ReactNode;
}) {
  const root = useRef<HTMLDivElement>(null);
  const [pressed, setPressed] = useState({ times: 0, at: -1 });
  const retrying = pressed.times > 0 && pressed.at === retry?.answers;

  // A retry that works takes the notice away, and the button with the focus too.
  useLayoutEffect(() => {
    const el = root.current;
    return () => {
      if (el?.contains(document.activeElement)) {
        document.querySelector<HTMLElement>("h1")?.focus();
      }
    };
  }, []);

  return (
    <div className={`notice notice--${tone}`} ref={root}>
      <Icon name={icon} size={18} />
      <div className="notice-text" role={tone === "danger" ? "alert" : undefined}>
        {/* New elements after every failed retry, so that it is announced again. */}
        <div key={retrying ? pressed.times - 1 : pressed.times}>
          {title ? <p className="notice-title">{title}</p> : null}
          {message ? <p className={title ? "notice-message" : undefined}>{message}</p> : null}
        </div>
      </div>
      {retry ? (
        // Not `disabled` while busy: that would drop the focus.
        <button
          type="button"
          className="btn btn--ghost btn--sm"
          aria-disabled={retrying || undefined}
          onClick={() => {
            if (retrying) return;
            setPressed(({ times }) => ({ times: times + 1, at: retry.answers }));
            retry.reload();
          }}
        >
          <BusyLabel busy={retrying} idle="Retry" working="Retrying…" />
        </button>
      ) : null}
      {action}
    </div>
  );
}

/** `what` could not be loaded. Old data may still be on screen. */
export function LoadError({ what, from }: { what: string; from: ApiResult<unknown> }) {
  if (!from.error) return null;
  return (
    <Notice
      title={`Couldn't ${from.data !== null ? "refresh" : "load"} ${what}`}
      message={from.error}
      retry={from}
    />
  );
}
