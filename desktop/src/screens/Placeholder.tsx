import { Screen } from "../components/Screen";
import { EmptyState } from "../components/EmptyState";
import type { IconName } from "../components/Icon";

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
      <EmptyState icon={icon} title={emptyTitle} hint={emptyHint} />
    </Screen>
  );
}
