import type { View } from "../lib/navigation";
import type { Shell } from "../shell/useShell";
import { Icon, type IconName } from "./Icon";

export interface NavEntry {
  view: View;
  label: string;
  icon: IconName;
}

const capped = (n: number) => (n > 99 ? "99+" : String(n));

function countFor(view: View, { conflicts, requests }: Shell) {
  if (view === "conflicts" && conflicts > 0) {
    return {
      n: conflicts,
      warn: true,
      means: `${conflicts === 1 ? "1 file needs" : `${conflicts} files need`} a decision`,
    };
  }
  if (view === "devices" && requests > 0) {
    return {
      n: requests,
      warn: false,
      means: requests === 1 ? "1 request" : `${requests} requests`,
    };
  }
  return null;
}

export function NavItem({
  entry,
  open,
  shell,
  onOpen,
}: {
  entry: NavEntry;
  open: boolean;
  shell: Shell;
  onOpen: () => void;
}) {
  const count = countFor(entry.view, shell);
  return (
    <button
      type="button"
      className="nav-item"
      aria-current={open ? "page" : undefined}
      aria-label={count ? `${entry.label}, ${count.means}` : undefined}
      onClick={onOpen}
    >
      <Icon name={entry.icon} size={18} bold={open} />
      <span>{entry.label}</span>
      {count ? (
        <span className={count.warn ? "nav-count nav-count--warn" : "nav-count"}>
          {capped(count.n)}
        </span>
      ) : null}
    </button>
  );
}
