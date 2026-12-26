import { Section } from "../../components/Section";
import { Group, SettingRow } from "../../components/SettingRow";
import { shortId } from "../../lib/format";
import type { NavigateProps } from "../../lib/navigation";
import type { SyncWords } from "../../lib/syncWords";
import type { Snapshot } from "./snapshot";
import { folderSummary } from "./summaries";

export function ThisDevice({
  snapshot: { status, folders },
  syncRow,
  onNavigate,
}: { snapshot: Snapshot; syncRow: SyncWords | null } & NavigateProps) {
  return (
    <Section title="This device">
      <Group>
        {syncRow ? <SettingRow title="Sync" hint={syncRow.detail} value={syncRow.title} /> : null}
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
