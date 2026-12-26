import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { isOnline } from "../../components/Device";
import type { Device } from "../../lib/api";
import { useEngine } from "../../lib/engine";
import { isRecent } from "../../lib/format";
import { useApi } from "../../lib/useApi";
import { askFriend } from "./askFriend";
import { HAS_FOLDERS, NO_ANSWER, NOTHING_SHARED, type Rank } from "./useFriendOrder";

const ASK_AGAIN_MS = 60_000;

export function useFriendFolders(
  friend: Device,
  onFirstAnswer: (id: string, rank: Rank) => void,
) {
  const { id, last_seen } = friend;
  const engine = useEngine();
  const { data, error, busy, loading, answers, reload } = useApi(
    () => askFriend(id),
    `sharing:${id}`,
  );
  const [pressed, setPressed] = useState(false);
  const seenWhenAsked = useRef(last_seen);

  const failure = engine === "online" ? error : null;
  const rank = data
    ? !data.reachable
      ? NO_ANSWER
      : data.folders.length > 0
        ? HAS_FOLDERS
        : NOTHING_SHARED
    : failure
      ? NO_ANSWER
      : null;

  useLayoutEffect(() => {
    if (rank !== null) onFirstAnswer(id, rank);
  }, [id, rank, onFirstAnswer]);

  useEffect(() => {
    if (!busy) setPressed(false);
  }, [busy]);

  const away = data?.reachable === false;
  useEffect(() => {
    if (!away || busy) return;
    if (isRecent(last_seen) && last_seen !== seenWhenAsked.current) {
      seenWhenAsked.current = last_seen;
      reload();
      return;
    }
    const t = window.setTimeout(reload, ASK_AGAIN_MS);
    return () => window.clearTimeout(t);
  }, [away, busy, last_seen, reload]);

  const asking = loading && engine !== "offline";
  const checking = busy && (pressed || (!data && !failure && asking));
  const online = isOnline(friend, engine) && !failure && !away;

  function refresh() {
    if (checking) return;
    setPressed(true);
    reload();
  }

  return { data, failure, away, asking, checking, online, refresh, retry: { answers, reload } };
}

export type FriendFolders = ReturnType<typeof useFriendFolders>;
