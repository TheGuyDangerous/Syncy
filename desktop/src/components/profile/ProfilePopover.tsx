import { useRef } from "react";
import { shortId } from "../../lib/format";
import { getPlatform } from "../../lib/useWindow";
import { CopyButton } from "../CopyButton";
import { Icon } from "../Icon";
import type { EngineSummary } from "./engineSummary";

function DeviceIdLine({ id }: { id: string }) {
  const text = useRef<HTMLSpanElement>(null);
  return (
    <div className="popover-row">
      <span className="popover-label">Device ID</span>
      <span className="mono" title={id} ref={text}>
        {shortId(id)}
      </span>
      <CopyButton text={id} source={text} what="device ID" />
    </div>
  );
}

export function ProfilePopover({
  summary,
  deviceId,
  onSettings,
}: {
  summary: EngineSummary;
  deviceId?: string;
  onSettings: () => void;
}) {
  return (
    <div className="popover" role="group" aria-label="This device">
      <div className="popover-state">
        <p className="popover-title">{summary.line}</p>
        <p className="popover-detail">{summary.detail}</p>
      </div>
      {deviceId ? <DeviceIdLine id={deviceId} /> : null}
      <div className="popover-row">
        <button type="button" className="popover-link" onClick={onSettings}>
          <Icon name="settings" />
          <span>Settings</span>
          <kbd>{getPlatform() === "macos" ? "⌘," : "Ctrl+,"}</kbd>
        </button>
      </div>
    </div>
  );
}
