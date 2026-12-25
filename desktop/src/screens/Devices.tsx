import { useEffect, useRef, useState, type FormEvent, type RefObject } from "react";
import {
  api,
  errorMessage,
  type AddFriendResult,
  type Device,
  type FriendRequest,
} from "../lib/api";
import { isRecent, isZeroTime, shortId, timeAgo } from "../lib/format";
import type { NavigateProps } from "../lib/navigation";
import { useApi } from "../lib/useApi";
import { Badge } from "../components/Badge";
import { BusyLabel } from "../components/BusyLabel";
import { Dialog } from "../components/Dialog";
import { EmptyState } from "../components/EmptyState";
import { Icon } from "../components/Icon";
import { List, Row, RowConfirm } from "../components/List";
import { Loading } from "../components/Loading";
import { Notice } from "../components/Notice";
import { Screen } from "../components/Screen";
import { Section } from "../components/Section";
import { Group } from "../components/SettingRow";
import { StatusText } from "../components/StatusDot";
import { useToast } from "../components/Toast";

interface Snapshot {
  invite: string;
  devices: Device[];
  requests: FriendRequest[];
}

async function loadFriends(): Promise<Snapshot> {
  const [invite, devices, requests] = await Promise.all([
    api.invite(),
    api.devices(),
    api.friendRequests(),
  ]);
  return { invite: invite.code, devices, requests };
}

interface Problem {
  title: string;
  message: string;
}

const NOTHING = { requests: [], friends: [] };

function isInvited(d: Device) {
  return !d.trusted && !!d.pending_outgoing;
}

export default function Devices({ autoOpen = false }: NavigateProps & { autoOpen?: boolean }) {
  const { data, error, loading, reload } = useApi(loadFriends, "devices");
  const toast = useToast();

  const [adding, setAdding] = useState(autoOpen);
  const [confirmId, setConfirmId] = useState<string | null>(null);
  const [removing, setRemoving] = useState(false);
  /** Requests that are being answered, by device id. */
  const [answering, setAnswering] = useState<Record<string, "accept" | "ignore">>({});
  /** Done, but still in the data until the engine answers again. */
  const [gone, setGone] = useState<{ requests: string[]; friends: string[] }>(NOTHING);
  const [problem, setProblem] = useState<Problem | null>(null);

  const addButton = useRef<HTMLButtonElement>(null);
  const opener = useRef<HTMLElement>(null);
  const notices = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const t = window.setInterval(reload, 10000);
    return () => window.clearInterval(t);
  }, [reload]);

  useEffect(() => setGone(NOTHING), [data]);

  // The row that caused it can be far down the list.
  useEffect(() => {
    if (problem) notices.current?.scrollIntoView({ block: "nearest" });
  }, [problem]);

  // Opened with "Add a friend" on another screen: the header button stands for it.
  useEffect(() => {
    opener.current ??= addButton.current;
  }, []);

  function openAdd(from: HTMLElement) {
    opener.current = from;
    setAdding(true);
  }

  function friendAdded() {
    // The button of the empty state is about to go away.
    opener.current = addButton.current;
    reload();
  }

  function answer(request: FriendRequest, how: "accept" | "ignore") {
    const id = request.from_id;
    if (answering[id]) return;
    setAnswering((a) => ({ ...a, [id]: how }));
    setProblem(null);
    (how === "accept" ? api.acceptFriendRequest(id) : api.rejectFriendRequest(id))
      .then(() => {
        setGone((g) => ({ ...g, requests: [...g.requests, id] }));
        if (how === "accept") toast(`You're now friends with ${request.name || shortId(id)}`);
        reload();
      })
      .catch((e: unknown) => {
        setProblem({ title: `Couldn't ${how} the request`, message: errorMessage(e) });
      })
      .finally(() => {
        setAnswering(({ [id]: _, ...rest }) => rest);
      });
  }

  function remove(device: Device) {
    const name = device.name || shortId(device.id);
    setRemoving(true);
    setProblem(null);
    api
      .unpairDevice(device.id)
      .then(() => {
        setGone((g) => ({ ...g, friends: [...g.friends, device.id] }));
        reload();
      })
      .catch((e: unknown) => {
        setProblem({
          title: isInvited(device)
            ? `Couldn't cancel the request to ${name}`
            : `Couldn't unfriend ${name}`,
          message: errorMessage(e),
        });
      })
      .finally(() => {
        setRemoving(false);
        setConfirmId(null);
      });
  }

  function requestRow(r: FriendRequest) {
    const busy = answering[r.from_id];
    return (
      <Row
        key={r.from_id}
        icon="devices"
        title={r.name || shortId(r.from_id)}
        suffix="wants to connect"
        detail={
          <>
            <span className="mono" title={r.from_id}>
              {shortId(r.from_id)}
            </span>
            {` · ${timeAgo(r.created_at)}`}
          </>
        }
        actions={
          <>
            <button
              type="button"
              className="btn btn--ghost btn--sm"
              aria-disabled={busy ? true : undefined}
              onClick={() => answer(r, "ignore")}
            >
              Ignore
            </button>
            <button
              type="button"
              className="btn btn--sm"
              aria-disabled={busy ? true : undefined}
              onClick={() => answer(r, "accept")}
            >
              <BusyLabel busy={busy === "accept"} idle="Accept" working="Working…" />
            </button>
          </>
        }
      />
    );
  }

  function friendRow(d: Device) {
    const name = d.name || shortId(d.id);
    const invited = isInvited(d);
    const asked = confirmId === d.id;
    return (
      <Row
        key={d.id}
        icon="devices"
        title={name}
        badges={
          invited ? <Badge>Invited</Badge> : !d.trusted ? <Badge>Not trusted</Badge> : null
        }
        detail={
          <span className="mono" title={d.id}>
            {shortId(d.id)}
          </span>
        }
        meta={<Presence device={d} />}
        actions={
          <button
            type="button"
            className="icon-btn"
            aria-label={invited ? `Cancel request to ${name}` : `Unfriend ${name}`}
            title={invited ? "Cancel request" : "Unfriend"}
            aria-expanded={asked}
            onClick={() => {
              if (!removing) setConfirmId(asked ? null : d.id);
            }}
          >
            <Icon name="trash" />
          </button>
        }
        below={
          asked ? (
            <RowConfirm
              question={invited ? "Cancel this request?" : "Unfriend? Syncing with them stops."}
              confirmLabel={invited ? "Remove" : "Unfriend"}
              busyLabel="Removing…"
              busy={removing}
              onConfirm={() => remove(d)}
              onCancel={() => setConfirmId(null)}
            />
          ) : null
        }
      />
    );
  }

  const requests = data?.requests.filter((r) => !gone.requests.includes(r.from_id)) ?? [];
  const friends = data?.devices.filter((d) => !gone.friends.includes(d.id)) ?? [];
  // When the engine is gone both say the same. The one with Retry stays.
  const shownProblem = problem && problem.message !== error ? problem : null;

  return (
    <Screen
      title="Devices"
      actions={
        <button
          type="button"
          ref={addButton}
          className="btn btn--primary"
          onClick={(e) => openAdd(e.currentTarget)}
        >
          <Icon name="plus" />
          Add a friend
        </button>
      }
    >
      {error || shownProblem ? (
        <div className="devices-notices" ref={notices}>
          {error ? (
            <Notice title="Couldn't load your devices" message={error} onRetry={reload} />
          ) : null}
          {shownProblem ? <Notice {...shownProblem} /> : null}
        </div>
      ) : null}

      {loading && !data && !error ? <Loading /> : null}

      {requests.length > 0 ? (
        <Section title="Incoming requests" note={`${requests.length} pending`}>
          <List label="Incoming requests">{requests.map(requestRow)}</List>
        </Section>
      ) : null}

      {data ? (
        <>
          <InviteCode
            code={data.invite}
            onFailed={() =>
              setProblem({
                title: "Couldn't copy your invite code",
                message: "The code is selected now, so you can copy it with the keyboard.",
              })
            }
          />
          <Section title="Friends" note={friends.length || undefined}>
            {friends.length > 0 ? (
              <List label="Friends">{friends.map(friendRow)}</List>
            ) : (
              <EmptyState
                size="small"
                icon="devices"
                title="No friends yet"
                hint="Share your code or add someone's."
                action={
                  <button
                    type="button"
                    className="btn btn--sm"
                    onClick={(e) => openAdd(e.currentTarget)}
                  >
                    Add a friend
                  </button>
                }
              />
            )}
          </Section>
        </>
      ) : null}

      {adding ? (
        <AddFriendDialog
          devices={data?.devices ?? []}
          onAdded={friendAdded}
          onClose={() => setAdding(false)}
          returnFocusRef={opener}
        />
      ) : null}
    </Screen>
  );
}

function Presence({ device }: { device: Device }) {
  if (isInvited(device)) return "Waiting for them to accept";
  if (device.trusted && isRecent(device.last_seen)) return <StatusText tone="ok" label="Online" />;
  return isZeroTime(device.last_seen) ? "Not seen yet" : `Seen ${timeAgo(device.last_seen)}`;
}

function InviteCode({ code, onFailed }: { code: string; onFailed: () => void }) {
  const [copied, setCopied] = useState(false);
  const text = useRef<HTMLParagraphElement>(null);
  const timer = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(timer.current), []);

  async function copy() {
    try {
      await navigator.clipboard.writeText(code);
    } catch {
      // Without access to the clipboard: select the code and copy the selection.
      if (text.current) window.getSelection()?.selectAllChildren(text.current);
      if (!document.execCommand("copy")) return onFailed();
      window.getSelection()?.removeAllRanges();
    }
    setCopied(true);
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setCopied(false), 1500);
  }

  return (
    <Section title="Your invite code">
      <Group>
        <div className="devices-invite">
          <p className="setting-hint">
            Share this code with someone to connect. You both approve it once.
          </p>
          <button type="button" className="btn btn--sm devices-copy" onClick={copy}>
            <Icon name={copied ? "check" : "copy"} size={14} />
            {copied ? "Copied" : "Copy"}
          </button>
          <p className="mono devices-code" ref={text}>
            {code}
          </p>
          <span className="sr-only" role="status">
            {copied ? "Copied" : ""}
          </span>
        </div>
      </Group>
    </Section>
  );
}

function resultText({ device, delivered }: AddFriendResult, wereFriends: boolean): string {
  const who = device.name || shortId(device.id);
  if (device.trusted) {
    return wereFriends
      ? `You're already friends with ${who}.`
      : `${who} had already sent you a request, so you're now friends.`;
  }
  return delivered
    ? "Request sent. They need to accept it on their device."
    : "Request saved. Their device isn't reachable right now, so Syncy will keep trying.";
}

function friendlyError(e: unknown): string {
  const message = errorMessage(e);
  return message.includes("not a Syncy invite code")
    ? "That isn't a Syncy invite code. Check that you copied all of it."
    : `Couldn't send the request: ${message}`;
}

function AddFriendDialog({
  devices,
  onAdded,
  onClose,
  returnFocusRef,
}: {
  devices: Device[];
  onAdded: () => void;
  onClose: () => void;
  returnFocusRef: RefObject<HTMLElement | null>;
}) {
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<string | null>(null);
  const field = useRef<HTMLInputElement>(null);
  const done = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (result) done.current?.focus();
  }, [result]);

  async function submit(e: FormEvent) {
    e.preventDefault();
    const trimmed = code.trim();
    if (!trimmed || busy || result) return;
    const friends = new Set(devices.filter((d) => d.trusted).map((d) => d.id));
    setBusy(true);
    setError(null);
    try {
      const added = await api.addFriend(trimmed);
      setResult(resultText(added, friends.has(added.device.id)));
      onAdded();
    } catch (err) {
      setError(friendlyError(err));
    }
    setBusy(false);
  }

  function another() {
    setCode("");
    setResult(null);
    field.current?.focus();
  }

  return (
    <Dialog open title="Add a friend" busy={busy} onClose={onClose} returnFocusRef={returnFocusRef}>
      <form onSubmit={submit}>
        <div className="field">
          <label className="field-label" htmlFor="devices-code">
            Their invite code
          </label>
          <input
            id="devices-code"
            ref={field}
            className="input input--mono"
            value={code}
            onChange={(e) => {
              setCode(e.target.value);
              setError(null);
            }}
            readOnly={busy || result !== null}
            placeholder="SYNCY1-…"
            aria-invalid={error !== null}
            aria-describedby="devices-code-note"
            spellCheck={false}
            autoCapitalize="off"
            autoComplete="off"
          />
          <div id="devices-code-note" className="devices-code-note">
            {error ? (
              <p className="form-error" role="alert" title={error}>
                {error}
              </p>
            ) : !result ? (
              <p className="field-help">
                Paste the code from their Devices screen. They'll get a request to approve.
              </p>
            ) : null}
            <div role="status">
              {result ? (
                <p className="form-ok devices-result">
                  <Icon name="check" />
                  <span>{result}</span>
                </p>
              ) : null}
            </div>
          </div>
        </div>
        {result ? (
          <div className="form-actions">
            <button type="button" className="btn" onClick={another}>
              Add another
            </button>
            <button type="button" ref={done} className="btn btn--primary" onClick={onClose}>
              Done
            </button>
          </div>
        ) : (
          <div className="form-actions">
            <button type="button" className="btn" onClick={onClose} disabled={busy}>
              Cancel
            </button>
            <button
              type="submit"
              className="btn btn--primary"
              disabled={!code.trim()}
              aria-disabled={busy || undefined}
            >
              <BusyLabel busy={busy} idle="Send request" working="Sending…" />
            </button>
          </div>
        )}
      </form>
    </Dialog>
  );
}
