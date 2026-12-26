import type { Navigate, View } from "../lib/navigation";
import type { Shell } from "../shell/useShell";
import { NavItem, type NavEntry } from "./NavItem";
import { ProfileRow } from "./profile/ProfileRow";

const GROUPS: NavEntry[][] = [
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
];

export function Sidebar({
  view,
  onNavigate,
  shell,
}: {
  view: View;
  onNavigate: Navigate;
  shell: Shell;
}) {
  return (
    <aside className="sidebar">
      <div className="sidebar-top" data-tauri-drag-region="deep" />
      <nav className="nav" aria-label="Main">
        {GROUPS.map((group) => (
          <ul key={group[0].view}>
            {group.map((entry) => (
              <li key={entry.view}>
                <NavItem
                  entry={entry}
                  open={view === entry.view}
                  shell={shell}
                  onOpen={() => onNavigate(entry.view)}
                />
              </li>
            ))}
          </ul>
        ))}
      </nav>
      <ProfileRow
        shell={shell}
        open={view === "settings"}
        onOpen={() => onNavigate("settings", "profile")}
      />
    </aside>
  );
}
