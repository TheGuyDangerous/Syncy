import { useState } from "react";
import { BusyLabel } from "../../components/BusyLabel";
import { List } from "../../components/List";
import { Notice, type Problem } from "../../components/Notice";
import { Section } from "../../components/Section";
import { StatusText } from "../../components/StatusDot";
import type { Device, Folder } from "../../lib/api";
import { deviceName } from "../../lib/format";
import { NoFolders } from "./NoFolders";
import { SharedRow } from "./SharedRow";
import { useFriendFolders } from "./useFriendFolders";
import type { Rank } from "./useFriendOrder";

export function FriendSection({
  friend,
  mine,
  onFirstAnswer,
  onAdded,
}: {
  friend: Device;
  mine: Map<string, Folder>;
  onFirstAnswer: (id: string, rank: Rank) => void;
  onAdded: () => void;
}) {
  const name = deviceName(friend);
  const shared = useFriendFolders(friend, onFirstAnswer);
  const { data, failure, checking, online, refresh, retry } = shared;
  const [problem, setProblem] = useState<Problem | null>(null);

  return (
    <Section
      title={
        <span title={`Shared by ${name}`}>
          Shared by <bdi>{name}</bdi>
        </span>
      }
      action={
        <>
          {online ? <StatusText tone="ok" label="Online" /> : null}
          <button
            type="button"
            className="btn btn--ghost btn--sm sharing-refresh"
            aria-disabled={checking || undefined}
            onClick={refresh}
          >
            <BusyLabel busy={checking} idle="Refresh" working="Checking…" />
          </button>
        </>
      }
    >
      {problem ? <Notice {...problem} /> : null}
      {failure ? (
        <Notice title={`Couldn't ask ${name}`} message={failure} retry={retry} />
      ) : null}
      <NoFolders name={name} friend={shared} />
      {data && data.folders.length > 0 ? (
        <List>
          {data.folders.map((f) => (
            <SharedRow
              key={f.id}
              folder={f}
              local={mine.get(f.id)}
              onProblem={setProblem}
              onAdded={onAdded}
            />
          ))}
        </List>
      ) : null}
    </Section>
  );
}
