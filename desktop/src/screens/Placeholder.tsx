import { Screen } from "../components/Screen";
import { EmptyState } from "../components/EmptyState";
import type { IconName } from "../components/Icon";

/** A page without data yet. It says so, and promises nothing. */
export default function Placeholder({
  title,
  icon,
  emptyTitle,
  emptyHint,
}: {
  title: string;
  icon: IconName;
  emptyTitle: string;
  emptyHint: string;
}) {
  return (
    <Screen title={title}>
      <EmptyState
        icon={icon}
        title={emptyTitle}
        hint={<span className="placeholder-hint">{emptyHint}</span>}
      />
    </Screen>
  );
}
