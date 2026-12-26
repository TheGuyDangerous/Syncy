import { EmptyState } from "../components/empty/EmptyState";
import { Screen } from "../components/Screen";

export default function Logs() {
  return (
    <Screen title="Logs">
      <EmptyState
        story="logs"
        title="Logs aren't available yet"
        hint="The sync engine's messages will show up here in a later version."
      />
    </Screen>
  );
}
