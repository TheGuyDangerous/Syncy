import type { ReactNode } from "react";
import { Section } from "../../components/Section";
import { Group, SettingRow } from "../../components/SettingRow";
import { shortId } from "../../lib/format";
import type { NavigateProps } from "../../lib/navigation";
import type { SyncWords } from "../../lib/syncWords";
import type { Snapshot } from "./snapshot";
import { folderSummary } from "./summaries";
import { Unwatched } from "./Unwatched";

export function ThisDevice({
  snapshot: { status, folders },
  syncRow,
  syncNow,
  onNavigate,
}: { snapshot: Snapshot; syncRow: SyncWords | null; syncNow: ReactNode } & NavigateProps) {
  return (
    <Section title="This device" action={syncNow}>
      <Group>
        {syncRow ? <SettingRow title="Sync" hint={syncRow.detail} value={syncRow.title} /> : null}
        <Unwatched status={status} folders={folders} />
        <SettingRow
          title="Folders"
          value={folderSummary(folders)}
          onOpen={() => onNavigate?.("folders")}
        />
        <SettingRow
          title="Device ID"
          value={
            <>
              <span className="mono" aria-hidden="true" title={status.device_id}>
                {shortId(status.device_id)}
              </span>
              <span className="sr-only">{status.device_id}</span>
            </>
          }
        />
      </Group>
    </Section>
  );
}
