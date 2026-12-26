import { Badge } from "../../components/Badge";
import { DeviceId, isInvited, Presence } from "../../components/Device";
import { EmptyRow } from "../../components/empty/EmptyRow";
import { List, Row } from "../../components/List";
import { Notice } from "../../components/Notice";
import { Section } from "../../components/Section";
import { Group, SettingRow } from "../../components/SettingRow";
import { useEngine } from "../../lib/engine";
import { deviceName, shortId } from "../../lib/format";
import type { NavigateProps } from "../../lib/navigation";
import { wantToConnect } from "./headline";
import type { Snapshot } from "./snapshot";
import { deviceSummary, folderSummary } from "./summaries";

export function Overview({ snapshot, onNavigate }: { snapshot: Snapshot } & NavigateProps) {
  const { status, folders, conflicts, requests } = snapshot;
  const engine = useEngine();
  const devices = snapshot.devices.filter((d) => d.id !== status.device_id);

  return (
    <>
      {conflicts.length > 0 && requests.length > 0 ? (
        <Notice
          tone="info"
          icon="devices"
          message={wantToConnect(requests.length)}
          action={
            <button type="button" className="btn btn--sm" onClick={() => onNavigate?.("devices")}>
              See requests
            </button>
          }
        />
      ) : null}

      <Section title="This device">
        <Group>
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

      <Section
        title="Devices"
        note={devices.length > 0 ? deviceSummary(devices, engine) : undefined}
        action={
          <button
            type="button"
            className="btn btn--link"
            aria-label="Manage devices"
            onClick={() => onNavigate?.("devices")}
          >
            Manage
          </button>
        }
      >
        {devices.length === 0 ? (
          <EmptyRow
            icon="devices"
            title="No devices yet"
            hint="Pair another device to start syncing with it."
          />
        ) : (
          <List>
            {devices.map((d) => (
              <Row
                key={d.id}
                icon="devices"
                title={deviceName(d)}
                badges={!d.trusted && !isInvited(d) ? <Badge>Not trusted</Badge> : null}
                detail={<DeviceId id={d.id} name={d.name} />}
                meta={<Presence device={d} />}
              />
            ))}
          </List>
        )}
      </Section>
    </>
  );
}
