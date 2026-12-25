import { useEffect } from "react";
import {
  api,
  type Conflict,
  type Device,
  type Folder,
  type FriendRequest,
  type Status,
} from "../lib/api";
import { useApi } from "../lib/useApi";
import type { Navigate, NavigateProps } from "../lib/navigation";
import { isRecent, isZeroTime, shortId, timeAgo } from "../lib/format";
import { Badge } from "../components/Badge";
import { EmptyState } from "../components/EmptyState";
import { List, Row } from "../components/List";
import { Loading } from "../components/Loading";
import { Notice } from "../components/Notice";
import { Screen } from "../components/Screen";
import { Section } from "../components/Section";
import { Group, SettingRow } from "../components/SettingRow";
import { StatusText } from "../components/StatusDot";

const REFRESH_MS = 15_000;

interface Snapshot {
  status: Status;
  folders: Folder[];
  devices: Device[];
  conflicts: Conflict[];
  requests: FriendRequest[];
}

async function loadSnapshot(): Promise<Snapshot> {
  const [status, folders, devices, conflicts, requests] = await Promise.all([
    api.status(),
    api.folders(),
    api.devices(),
    api.conflicts(),
    api.friendRequests(),
  ]);
  return { status, folders, devices, conflicts, requests };
}

interface Headline {
  title: string;
  lead: string;
  action?: { label: string; go: Parameters<Navigate> };
}

const wantToConnect = (n: number) =>
  n === 1 ? "1 device wants to connect" : `${n} devices want to connect`;

/** The title answers "does anything need me?". The first thing that does wins. */
function headline({ conflicts, requests, folders, devices }: Snapshot): Headline {
  if (conflicts.length > 0) {
    const one = conflicts.length === 1;
    return {
      title: one ? "1 file needs a decision" : `${conflicts.length} files need a decision`,
      lead: `${one ? "It was" : "They were"} changed in two places at once. Syncy kept both copies.`,
      action: { label: "Review conflicts", go: ["conflicts"] },
    };
  }
  if (requests.length > 0) {
    return {
      title: wantToConnect(requests.length),
      lead: `${requests.length === 1 ? "It" : "They"} used your invite code. Accept only people you know.`,
      action: { label: "See requests", go: ["devices"] },
    };
  }
  if (folders.length === 0) {
    return {
      title: "Add your first folder",
      lead: "Syncy keeps it in step with the devices you connect.",
      action: { label: "Add folder", go: ["folders", "add"] },
    };
  }
  if (devices.length === 0) {
    return {
      title: "Connect your first device",
      lead: "Share your invite code, or add a friend's code.",
      action: { label: "Add a friend", go: ["devices", "add"] },
    };
  }
  return {
    title: "Nothing needs your attention",
    lead: "No conflicts, and no one is waiting for an answer.",
  };
}

/** "3, all active", "10, 2 paused". One folder is never "all" of them. */
function folderSummary(folders: Folder[]): string {
  const total = folders.length;
  const paused = folders.filter((f) => f.paused).length;
  if (total === 0) return "None yet";
  if (total === 1) return paused ? "1, paused" : "1, active";
  if (paused === 0) return `${total}, all active`;
  return paused === total ? `${total}, all paused` : `${total}, ${paused} paused`;
}

function deviceSummary(devices: Device[]): string {
  const total = devices.length;
  const online = devices.filter((d) => isRecent(d.last_seen)).length;
  if (online > 0) return `${online} of ${total} online`;
  return total === 1 ? "1, offline" : `${total}, all offline`;
}

function presence(d: Device) {
  if (d.pending_outgoing) return "Waiting for them to accept";
  if (isRecent(d.last_seen)) return <StatusText tone="ok" label="Online" />;
  return isZeroTime(d.last_seen) ? "Not seen yet" : `Seen ${timeAgo(d.last_seen)}`;
}

export default function Dashboard({ onNavigate }: NavigateProps) {
  const { data, error, loading, reload } = useApi(loadSnapshot, "dashboard");

  useEffect(() => {
    const t = window.setInterval(reload, REFRESH_MS);
    return () => window.clearInterval(t);
  }, [reload]);

  // Old data after a failed refresh is no reason to say that all is well.
  const now = data && !error ? headline(data) : null;

  return (
    <Screen
      size="large"
      title={now?.title ?? "Dashboard"}
      lead={now?.lead}
      actions={
        now?.action ? (
          <button
            type="button"
            className="btn btn--primary"
            onClick={() => onNavigate?.(...now.action!.go)}
          >
            {now.action.label}
          </button>
        ) : undefined
      }
    >
      {error ? (
        <Notice
          title={data ? "Couldn't refresh the dashboard" : "Couldn't load the dashboard"}
          message={error}
          onRetry={reload}
        />
      ) : null}
      {loading && !data ? <Loading /> : null}
      {data ? <Overview snapshot={data} onNavigate={onNavigate} /> : null}
    </Screen>
  );
}

function Overview({ snapshot, onNavigate }: { snapshot: Snapshot } & NavigateProps) {
  const { status, folders, conflicts, requests } = snapshot;
  const devices = snapshot.devices.filter((d) => d.id !== status.device_id);

  return (
    <>
      {conflicts.length > 0 && requests.length > 0 ? (
        <Notice
          tone="info"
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
        note={devices.length > 0 ? deviceSummary(devices) : undefined}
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
          <EmptyState
            size="small"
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
                title={d.name || shortId(d.id)}
                badges={!d.trusted && !d.pending_outgoing ? <Badge>Not trusted</Badge> : null}
                detail={
                  <span className={d.name ? "mono" : undefined} title={d.id}>
                    {d.name ? shortId(d.id) : "No name"}
                  </span>
                }
                meta={presence(d)}
              />
            ))}
          </List>
        )}
      </Section>
    </>
  );
}
