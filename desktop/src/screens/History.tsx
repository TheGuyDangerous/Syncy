import { EmptyState } from "../components/empty/EmptyState";
import { Screen } from "../components/Screen";

export default function History() {
  return (
    <Screen title="History">
      <EmptyState
        story="history"
        title="History isn't available yet"
        hint="Syncy doesn't keep a record of past syncs yet. Conflicts and Versions show what it kept."
      />
    </Screen>
  );
}
