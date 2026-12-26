import { EmptyRow } from "../components/empty/EmptyRow";
import { EmptyState } from "../components/empty/EmptyState";
import { useLeaving } from "../components/empty/useLeaving";
import { Loading } from "../components/Loading";
import { LoadError } from "../components/Notice";
import { Screen } from "../components/Screen";
import { api } from "../lib/api";
import type { NavigateProps } from "../lib/navigation";
import { useApi, useRefresh } from "../lib/useApi";
import { FriendList } from "./sharing/FriendList";
import { YouShare } from "./sharing/YouShare";

const REFRESH_MS = 10_000;
const HINT = "Add a friend, and the folders they share with you show up here.";

async function loadSharing() {
  const [devices, folders] = await Promise.all([api.devices(), api.folders()]);
  return { friends: devices.filter((d) => d.trusted), folders };
}

function GoToDevices({ primary = false, onGo }: { primary?: boolean; onGo: () => void }) {
  return (
    <button type="button" className={`btn ${primary ? "btn--primary" : "btn--sm"}`} onClick={onGo}>
      Go to Devices
    </button>
  );
}

export default function Transfers({ onNavigate }: NavigateProps) {
  const sharing = useApi(loadSharing, "sharing");
  const { data, loading, reload } = sharing;
  useRefresh(sharing, REFRESH_MS);

  const alone = data !== null && data.friends.length === 0;
  const { empty: nothing, leaving } = useLeaving(alone && data.folders.length === 0);
  const toDevices = () => onNavigate?.("devices");
  return (
    <Screen
      title="Sharing"
      lead={
        nothing ? undefined : "Folders your friends share with you, and what you share with them."
      }
    >
      <LoadError what="shared folders" from={sharing} />
      {loading && !data ? <Loading /> : null}

      {nothing ? (
        <EmptyState
          story="sharing"
          leaving={leaving}
          title="No friends yet"
          hint={HINT}
          action={<GoToDevices primary onGo={toDevices} />}
        />
      ) : null}

      {alone && !nothing ? (
        <EmptyRow
          icon="devices"
          title="No friends yet"
          hint={HINT}
          action={<GoToDevices onGo={toDevices} />}
        />
      ) : null}

      {data && !alone && !nothing ? (
        <FriendList friends={data.friends} mine={data.folders} onAdded={reload} />
      ) : null}

      {data && !nothing ? (
        <YouShare folders={data.folders} onAdd={() => onNavigate?.("folders")} />
      ) : null}
    </Screen>
  );
}
