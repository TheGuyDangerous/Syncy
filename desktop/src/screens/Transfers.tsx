import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { open } from "@tauri-apps/plugin-dialog";
import {
  api,
  ApiError,
  errorMessage,
  type Device,
  type Folder,
  type SharedFolder,
} from "../lib/api";
import { useEngine } from "../lib/engine";
import { useApi } from "../lib/useApi";
import type { NavigateProps } from "../lib/navigation";
import { isRecent, shortId } from "../lib/format";
import { Badge } from "../components/Badge";
import { BusyLabel } from "../components/BusyLabel";
import { EmptyState } from "../components/EmptyState";
import { List, Row } from "../components/List";
import { Loading } from "../components/Loading";
import { Notice } from "../components/Notice";
import { PathText } from "../components/PathText";
import { Screen } from "../components/Screen";
import { Section } from "../components/Section";
import { StatusDot, StatusText } from "../components/StatusDot";
import { useToast } from "../components/Toast";

const REFRESH_MS = 10_000;
/** How often a friend who could not be reached is asked again. */
const ASK_AGAIN_MS = 60_000;

interface Snapshot {
  devices: Device[];
  folders: Folder[];
}

async function loadSharing(): Promise<Snapshot> {
  const [devices, folders] = await Promise.all([api.devices(), api.folders()]);
  return { devices, folders };
}

interface Answer {
  reachable: boolean;
  folders: SharedFolder[];
}

async function askFriend(id: string): Promise<Answer> {
  try {
    return { reachable: true, folders: await api.friendFolders(id) };
  } catch (e) {
    // The engine's word for a friend who is offline. That is not a failure.
    if (e instanceof ApiError && e.status === 502) return { reachable: false, folders: [] };
    throw e;
  }
}

/** Where a friend goes in the list. Those who have something to offer come first. */
type Rank = 0 | 1 | 2 | 3;
const HAS_FOLDERS = 0;
const ASKING = 1;
const NOTHING_SHARED = 2;
const NO_ANSWER = 3;

/**
 * Sorts the friends by their first answer. A later answer moves nothing, and
 * neither does the first one while the pointer or the focus is in the list.
 */
function useFriendOrder(friends: Device[], held: boolean) {
  const [ranks, setRanks] = useState<Record<string, Rank>>({});
  const onFirstAnswer = useCallback(
    (id: string, rank: Rank) => setRanks((all) => (id in all ? all : { ...all, [id]: rank })),
    [],
  );

  const known = friends
    .map((f) => f.id)
    .sort()
    .join();
  const sorted = useMemo(() => {
    const rank = (f: Device) => ranks[f.id] ?? ASKING;
    return [...friends].sort((a, b) => rank(a) - rank(b)).map((f) => f.id);
  }, [known, ranks]);

  const [order, setOrder] = useState(sorted);
  if (!held && order !== sorted) setOrder(sorted);

  const place = (f: Device) => {
    const at = order.indexOf(f.id);
    return at < 0 ? order.length : at;
  };
  return { ordered: [...friends].sort((a, b) => place(a) - place(b)), onFirstAnswer };
}

export default function Transfers({ onNavigate }: NavigateProps) {
  const { data, error, loading, reload } = useApi(loadSharing, "sharing");
  const [pointerInside, setPointerInside] = useState(false);
  const [focusInside, setFocusInside] = useState(false);

  const friends = (data?.devices ?? []).filter((d) => d.trusted);
  const mine = data?.folders ?? [];
  const mineById = new Map(mine.map((f) => [f.id, f]));
  const { ordered, onFirstAnswer } = useFriendOrder(friends, pointerInside || focusInside);

  useEffect(() => {
    const t = window.setInterval(reload, REFRESH_MS);
    return () => window.clearInterval(t);
  }, [reload]);

  return (
    <Screen
      title="Sharing"
      lead="Folders your friends share with you, and what you share with them."
    >
      {error ? (
        <Notice
          title={data ? "Couldn't refresh sharing" : "Couldn't load sharing"}
          message={error}
          onRetry={reload}
        />
      ) : null}
      {loading && !data ? <Loading /> : null}

      {data && friends.length === 0 ? (
        <EmptyState
          icon="devices"
          title="No friends yet"
          hint="Add a friend, and their shared folders show up here."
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

      {ordered.length > 0 ? (
        <div
          className="sharing-friends"
          onPointerEnter={() => setPointerInside(true)}
          onPointerLeave={() => setPointerInside(false)}
          onFocus={() => setFocusInside(true)}
          onBlur={(e) => {
            // When the window itself loses the focus, the button here still has it.
            if (e.target !== document.activeElement && !e.currentTarget.contains(e.relatedTarget)) {
              setFocusInside(false);
            }
          }}
        >
          {ordered.map((f) => (
            <FriendSection
              key={f.id}
              friend={f}
              mine={mineById}
              onFirstAnswer={onFirstAnswer}
              onAdded={reload}
            />
          ))}
        </div>
      ) : null}

      {data ? (
        <Section title="You share" note={mine.length > 0 ? mine.length : undefined}>
          {mine.length === 0 ? (
            <EmptyState
              size="small"
              icon="folder"
              title="You aren't sharing anything yet"
              hint="Add a folder and your friends can pick it up here."
              action={
                <button
                  type="button"
                  className="btn btn--sm"
                  onClick={() => onNavigate?.("folders")}
                >
                  Go to Folders
                </button>
              }
            />
          ) : (
            <List>
              {mine.map((f) => (
                <Row
                  key={f.id}
                  icon="folder"
                  title={f.label || f.id}
                  badges={f.paused ? <Badge>Paused</Badge> : null}
                  detail={<PathText path={f.path} />}
                  meta="Visible to friends"
                />
              ))}
            </List>
          )}
        </Section>
      ) : null}
    </Screen>
  );
}

interface Problem {
  title: string;
  message: string;
}

function FriendSection({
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
  const { id, last_seen } = friend;
  const name = friend.name || shortId(id);
  const engine = useEngine();
  const { data, error, busy, loading, reload } = useApi(() => askFriend(id), `sharing:${id}`);
  const [pressed, setPressed] = useState(false);
  const [problem, setProblem] = useState<Problem | null>(null);
  const seenWhenAsked = useRef(last_seen);

  // The page says it once when the engine is gone. It is not every friend's fault.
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

  // Before the paint, so that remembered answers are in order in the first frame.
  useLayoutEffect(() => {
    if (rank !== null) onFirstAnswer(id, rank);
  }, [id, rank, onFirstAnswer]);

  // Only a refresh that the user asked for shows on the button.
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

  const checking = busy && (pressed || (!data && !failure));
  const online = isRecent(last_seen) && !failure && !away;

  function refresh() {
    if (checking) return;
    setPressed(true);
    reload();
  }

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
          {/* Not `disabled` while busy: that would drop the focus. */}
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
        <Notice title={`Couldn't ask ${name}`} message={failure} onRetry={refresh} />
      ) : null}

      {!data && !failure ? (
        loading ? (
          <div className="empty empty--small sharing-asking">
            <StatusDot tone="sync" />
            <p>Asking {name} what they share…</p>
          </div>
        ) : (
          <EmptyState
            size="small"
            icon="devices"
            title={`Couldn't ask ${name} yet`}
            hint="Syncy asks again as soon as the sync engine answers."
          />
        )
      ) : null}

      {away && !failure ? (
        <EmptyState
          size="small"
          icon="devices"
          title={`${name} isn't reachable right now`}
          hint="Their folders show up here when the device is back online."
        />
      ) : null}

      {data?.reachable && data.folders.length === 0 && !failure ? (
        <EmptyState size="small" icon="folder" title={`${name} isn't sharing any folders yet`} />
      ) : null}

      {data && data.folders.length > 0 ? (
        <List>
          {data.folders.map((f) => {
            const local = mine.get(f.id);
            return (
              <Row
                key={f.id}
                icon="folder"
                title={f.label || f.id}
                detail={[
                  f.label ? (
                    <span className="mono" title={f.id}>
                      {f.id}
                    </span>
                  ) : null,
                  local ? <PathText path={local.path} /> : null,
                ]}
                meta={local ? (local.paused ? "Paused here" : "Syncing here") : null}
                actions={
                  local ? null : (
                    <AddButton folder={f} onProblem={setProblem} onAdded={onAdded} />
                  )
                }
              />
            );
          })}
        </List>
      ) : null}
    </Section>
  );
}

/** Asks where to keep a friend's folder, then starts to sync it there. */
function AddButton({
  folder,
  onProblem,
  onAdded,
}: {
  folder: SharedFolder;
  onProblem: (problem: Problem | null) => void;
  onAdded: () => void;
}) {
  const label = folder.label || folder.id;
  const toast = useToast();
  const [adding, setAdding] = useState(false);
  const choosing = useRef(false);
  const button = useRef<HTMLButtonElement>(null);

  // Once the folder is here this button goes away. Its focus goes to the next one
  // for this friend, or back to Refresh.
  useLayoutEffect(() => {
    const el = button.current;
    return () => {
      if (!el || el !== document.activeElement) return;
      const all = [...(el.closest("section")?.querySelectorAll("button") ?? [])];
      (all[all.indexOf(el) + 1] ?? all[0]).focus();
    };
  }, []);

  async function add() {
    if (choosing.current || adding) return;
    onProblem(null);
    choosing.current = true;
    let path: string | null;
    try {
      path = await open({
        directory: true,
        multiple: false,
        title: `Choose where to keep ${label}`,
      });
    } catch (e) {
      onProblem({ title: "Couldn't open the folder picker", message: errorMessage(e) });
      return;
    } finally {
      choosing.current = false;
    }
    if (typeof path !== "string") return;
    setAdding(true);
    try {
      await api.addFolder({ id: folder.id, path, label, direction: "sendreceive" });
    } catch (e) {
      setAdding(false);
      onProblem({ title: `Couldn't add ${label}`, message: errorMessage(e) });
      return;
    }
    // It stays "Adding…" until the refreshed list replaces this button.
    toast(`Added ${label}`);
    onAdded();
  }

  return (
    <button
      ref={button}
      type="button"
      className="btn btn--sm"
      aria-disabled={adding || undefined}
      onClick={() => void add()}
    >
      <BusyLabel busy={adding} idle="Add to this device…" working="Adding…" />
    </button>
  );
}
