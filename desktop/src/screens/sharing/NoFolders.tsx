import { EmptyRow } from "../../components/empty/EmptyRow";
import { StatusDot } from "../../components/StatusDot";
import type { FriendFolders } from "./useFriendFolders";

export function NoFolders({ name, friend }: { name: string; friend: FriendFolders }) {
  const { data, failure, away, asking } = friend;
  if (failure || (data && data.folders.length > 0)) return null;
  if (!data && asking) {
    return (
      <div className="empty-row sharing-asking">
        <StatusDot tone="sync" />
        <p>Asking {name} what they share…</p>
      </div>
    );
  }
  if (!data) {
    return (
      <EmptyRow
        icon="devices"
        title={`Couldn't ask ${name} yet`}
        hint="Syncy asks again as soon as the sync engine answers."
      />
    );
  }
  if (away) {
    return (
      <EmptyRow
        icon="devices"
        title={`${name} isn't reachable right now`}
        hint="Their folders show up here when the device is back online."
      />
    );
  }
  return <EmptyRow icon="folder" title={`${name} isn't sharing any folders yet`} />;
}
