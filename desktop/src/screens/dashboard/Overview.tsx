import { Badge } from "../../components/Badge";
import { DeviceFacts, isInvited, Presence } from "../../components/Device";
import { EmptyRow } from "../../components/empty/EmptyRow";
import { List, Row } from "../../components/List";
import { Notice } from "../../components/Notice";
import { Section } from "../../components/Section";
import { useEngine } from "../../lib/engine";
import { useFeed } from "../../lib/events";
import { deviceName } from "../../lib/format";
import type { NavigateProps } from "../../lib/navigation";
import type { SyncWords } from "../../lib/syncWords";
import { wantToConnect } from "./headline";
import type { Snapshot } from "./snapshot";
import { deviceSummary } from "./summaries";
import { ThisDevice } from "./ThisDevice";

export function Overview({
  snapshot,
  syncRow,
  requestsNotice,
  onNavigate,
}: {
  snapshot: Snapshot;
  syncRow: SyncWords | null;
  requestsNotice: boolean;
} & NavigateProps) {
  const { status, requests } = snapshot;
  const engine = useEngine();
  const feed = useFeed();
  const devices = snapshot.devices.filter((d) => d.id !== status.device_id);

  return (
    <>
      {requestsNotice ? (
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

      <ThisDevice snapshot={snapshot} syncRow={syncRow} onNavigate={onNavigate} />

      <Section
        title="Devices"
        note={devices.length > 0 ? deviceSummary(devices, engine, feed) : undefined}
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
                detail={<DeviceFacts device={d} />}
                meta={<Presence device={d} />}
              />
            ))}
          </List>
        )}
      </Section>
    </>
  );
}
