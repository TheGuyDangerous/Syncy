import type { EngineState } from "../lib/engine";
import { shortId } from "../lib/format";
import type { View } from "../lib/navigation";
import { Icon, type IconName } from "./Icon";
import { StatusDot } from "./StatusDot";

interface Item {
  view: View;
  label: string;
  icon: IconName;
}

const GROUPS: Item[][] = [
  [
    { view: "dashboard", label: "Dashboard", icon: "dashboard" },
    { view: "folders", label: "Folders", icon: "folder" },
    { view: "devices", label: "Devices", icon: "devices" },
    { view: "transfers", label: "Sharing", icon: "transfers" },
  ],
  [
    { view: "conflicts", label: "Conflicts", icon: "conflicts" },
    { view: "versions", label: "Versions", icon: "versions" },
    { view: "history", label: "History", icon: "history" },
    { view: "logs", label: "Logs", icon: "logs" },
  ],
  [{ view: "settings", label: "Settings", icon: "settings" }],
];

const ENGINE_TEXT: Record<EngineState, string> = {
  online: "Syncy is running",
  connecting: "Connecting…",
  offline: "Engine offline",
};

const capped = (n: number) => (n > 99 ? "99+" : String(n));

export function Sidebar({
  view,
  onNavigate,
  engine,
  deviceId,
  conflicts,
  requests,
}: {
  view: View;
  onNavigate: (view: View) => void;
  engine: EngineState;
  deviceId?: string;
  conflicts: number;
  requests: number;
}) {
  function itemName({ view, label }: Item): string | undefined {
    if (view === "conflicts" && conflicts > 0) {
      return `${label}, ${conflicts === 1 ? "1 file needs" : `${conflicts} files need`} a decision`;
    }
    if (view === "devices" && requests > 0) {
      return `${label}, ${requests === 1 ? "1 request" : `${requests} requests`}`;
    }
    return undefined;
  }

  return (
    <aside className="sidebar">
      <div className="sidebar-top" data-tauri-drag-region="deep" />
      <nav className="nav" aria-label="Main">
        {GROUPS.map((group) => (
          <ul key={group[0].view}>
            {group.map((item) => (
              <li key={item.view}>
                <button
                  type="button"
                  className="nav-item"
                  aria-current={view === item.view ? "page" : undefined}
                  aria-label={itemName(item)}
                  onClick={() => onNavigate(item.view)}
                >
                  <Icon name={item.icon} size={18} />
                  <span className="nav-label">{item.label}</span>
                  {item.view === "conflicts" && conflicts > 0 ? (
                    <span className="nav-count nav-count--warn">{capped(conflicts)}</span>
                  ) : null}
                  {item.view === "devices" && requests > 0 ? (
                    <span className="nav-count">{capped(requests)}</span>
                  ) : null}
                </button>
              </li>
            ))}
          </ul>
        ))}
      </nav>
      <div className="side-foot">
        <StatusDot tone={engine === "online" ? "ok" : "idle"} />
        <p className="side-foot-state" role="status">
          {ENGINE_TEXT[engine]}
        </p>
        <p className="side-foot-id">
          {deviceId ? (
            <>
              <span aria-hidden="true" title={deviceId}>
                {shortId(deviceId)}
              </span>
              <span className="sr-only">This device's ID: {deviceId}</span>
            </>
          ) : null}
        </p>
      </div>
    </aside>
  );
}
