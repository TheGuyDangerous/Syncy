import { useId } from "react";
import type { Shell } from "../../shell/useShell";
import { useProfile } from "../../lib/profile";
import { Avatar } from "../Avatar";
import { Icon } from "../Icon";
import { engineSummary } from "./engineSummary";
import { ProfilePopover } from "./ProfilePopover";
import { StateMark } from "./StateMark";
import { usePopover } from "./usePopover";

export function ProfileRow({
  shell,
  open,
  onOpen,
}: {
  shell: Shell;
  open: boolean;
  onOpen: () => void;
}) {
  const { name, icon, tone } = useProfile();
  const shown = name.trim();
  const { engine, conflicts, requests, deviceId } = shell;
  const summary = engineSummary(engine, conflicts, requests, deviceId !== undefined);
  const popover = usePopover();
  const id = useId();

  function openSettings() {
    popover.close();
    onOpen();
  }

  return (
    <div className="profile" {...popover.handlers}>
      <button
        type="button"
        ref={popover.anchor}
        className="profile-row"
        aria-current={open ? "page" : undefined}
        aria-label={`Settings, ${shown || "add your name"}`}
        aria-describedby={id}
        onClick={openSettings}
      >
        <span className="profile-avatar">
          <Avatar icon={icon} tone={tone} size={32} />
          <StateMark mark={summary.mark} />
        </span>
        <span className="profile-text">
          <span className="profile-name">
            <bdi>{shown || "Add your name"}</bdi>
          </span>
          <span className="profile-state" id={id}>
            {summary.line}
          </span>
        </span>
      </button>
      {summary.mark === "off" ? (
        <button
          type="button"
          className="icon-btn profile-retry"
          aria-label="Try to reach the sync engine again"
          title="Try again"
          aria-disabled={shell.busy || undefined}
          onClick={() => {
            if (!shell.busy) shell.retry();
          }}
        >
          <Icon name="retry" size={14} />
        </button>
      ) : null}
      <p className="sr-only" role="status">
        {summary.line}
      </p>
      {popover.open ? (
        <ProfilePopover summary={summary} deviceId={deviceId} onSettings={openSettings} />
      ) : null}
    </div>
  );
}
