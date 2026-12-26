import { EmptyState } from "../components/empty/EmptyState";
import { Loading } from "../components/Loading";
import { LoadError } from "../components/Notice";
import { Screen } from "../components/Screen";
import { api } from "../lib/api";
import type { NavigateProps } from "../lib/navigation";
import { useApi, useRefresh } from "../lib/useApi";
import { FriendList } from "./sharing/FriendList";
import { YouShare } from "./sharing/YouShare";

const REFRESH_MS = 10_000;

async function loadSharing() {
  const [devices, folders] = await Promise.all([api.devices(), api.folders()]);
  return { friends: devices.filter((d) => d.trusted), folders };
}

export default function Transfers({ onNavigate }: NavigateProps) {
  const sharing = useApi(loadSharing, "sharing");
  const { data, loading, reload } = sharing;
  useRefresh(sharing, REFRESH_MS);

  const alone = data !== null && data.friends.length === 0;
  const nothing = alone && data.folders.length === 0;
  return (
    <Screen
      title="Sharing"
      lead={
        nothing ? undefined : "Folders your friends share with you, and what you share with them."
      }
    >
      <LoadError what="shared folders" from={sharing} />
      {loading && !data ? <Loading /> : null}

      {data && !alone ? (
        <FriendList friends={data.friends} mine={data.folders} onAdded={reload} />
      ) : null}

      {data && !nothing ? (
        <YouShare folders={data.folders} onAdd={() => onNavigate?.("folders")} />
      ) : null}

      {alone ? (
        <EmptyState
          icon="transfers"
          title="No friends yet"
          hint="Add a friend. The folders they share with you show up here."
          action={
            <button
              type="button"
              className="btn btn--primary"
              onClick={() => onNavigate?.("devices")}
            >
              Go to Devices
            </button>
          }
        />
      ) : null}
    </Screen>
  );
}
