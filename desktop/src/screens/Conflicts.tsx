import { EmptyState } from "../components/empty/EmptyState";
import { useLeaving } from "../components/empty/useLeaving";
import { List } from "../components/List";
import { Loading } from "../components/Loading";
import { LoadError } from "../components/Notice";
import { Screen } from "../components/Screen";
import { Section } from "../components/Section";
import { api, type Conflict } from "../lib/api";
import type { NavigateProps } from "../lib/navigation";
import { useApi, useRefresh } from "../lib/useApi";
import { ConflictRow } from "./conflicts/ConflictRow";

const REFRESH_MS = 15_000;

const LEAD =
  "These files were changed in two places before they could sync. Open the folder, keep the copy you want and delete the other.";

const keyOf = (c: Conflict) => `${c.folder_id}:${c.path}`;

export default function Conflicts({ onNavigate }: NavigateProps) {
  const conflicts = useApi(api.conflicts, "conflicts");
  const { data, error, loading } = conflicts;
  const folders = useApi(api.folders, "folders").data;

  useRefresh(conflicts, REFRESH_MS);

  const { empty, leaving } = useLeaving(data?.length === 0);
  const some = !empty && data !== null;
  return (
    <Screen title="Conflicts" lead={some ? LEAD : undefined}>
      <LoadError what="conflicts" from={conflicts} />
      {loading && !data ? <Loading /> : null}

      {some ? (
        <Section
          title={data.length === 1 ? "1 conflicting file" : `${data.length} conflicting files`}
        >
          <List>
            {data.map((c) => (
              <ConflictRow
                key={keyOf(c)}
                conflict={c}
                folder={folders?.find((f) => f.id === c.folder_id)}
                onOpenSettings={() => onNavigate?.("settings", "integrations")}
              />
            ))}
          </List>
        </Section>
      ) : null}

      {empty && !error ? (
        <EmptyState
          story="conflicts"
          leaving={leaving}
          title="No conflicts"
          hint="If two devices change the same file before it syncs, both copies wait for you here."
        />
      ) : null}
    </Screen>
  );
}
