import { useEffect, useState } from "react";
import { api, errorMessage, type Conflict, type Folder } from "../lib/api";
import { formatDateTime, parseConflict, splitPath } from "../lib/format";
import type { NavigateProps } from "../lib/navigation";
import { useApi } from "../lib/useApi";
import { EmptyState } from "../components/EmptyState";
import { Icon } from "../components/Icon";
import { List, Row } from "../components/List";
import { Loading } from "../components/Loading";
import { Notice } from "../components/Notice";
import { PathText } from "../components/PathText";
import { Screen } from "../components/Screen";
import { Section } from "../components/Section";

const REFRESH_MS = 15_000;

type Answer = { kind: "text" | "error"; text: string } | { kind: "off" };

const keyOf = (c: Conflict) => `${c.folder_id}:${c.path}`;

/** What a row says about a conflict. The engine only sends the path of the copy. */
function describe({ folder_id, path }: Conflict, folder?: Folder) {
  const copy = parseConflict(path);
  const { head, tail } = splitPath(copy?.file ?? path);
  const windows = folder?.path.includes("\\") ?? false;
  return {
    name: tail.replace(/^[\\/]/, ""),
    folder: folder?.label || folder_id,
    parent: head,
    from: copy ? `Other copy from ${copy.device}, ${formatDateTime(copy.when)}` : null,
    fullPath: folder
      ? folder.path.replace(/[\\/]+$/, "") +
        (windows ? `\\${path.replace(/\//g, "\\")}` : `/${path}`)
      : path,
  };
}

function Explanation({ answer, onOpenSettings }: { answer: Answer; onOpenSettings: () => void }) {
  if (answer.kind === "off") {
    return (
      <div className="conflicts-answer" role="status">
        Turn on the AI assistant to use this.{" "}
        <button type="button" className="btn btn--link" onClick={onOpenSettings}>
          Open Settings
        </button>
      </div>
    );
  }
  if (answer.kind === "error") {
    return (
      <div className="conflicts-answer" role="alert">
        <p className="conflicts-failed">Couldn't explain this conflict</p>
        <p className="conflicts-reason">{answer.text}</p>
      </div>
    );
  }
  return (
    <p className="conflicts-answer" role="status">
      {answer.text}
    </p>
  );
}

function ConflictRow({
  conflict,
  folder,
  onOpenSettings,
}: {
  conflict: Conflict;
  folder?: Folder;
  onOpenSettings: () => void;
}) {
  const [busy, setBusy] = useState(false);
  const [answer, setAnswer] = useState<Answer | null>(null);
  const about = describe(conflict, folder);

  async function explain() {
    if (busy) return;
    setBusy(true);
    try {
      const { text } = await api.explainConflict({
        folder: conflict.folder_id,
        path: conflict.path,
      });
      setAnswer({ kind: "text", text });
    } catch (e) {
      const text = errorMessage(e);
      setAnswer(text.includes("disabled") ? { kind: "off" } : { kind: "error", text });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Row
      icon="conflicts"
      title={about.name}
      detail={[
        <span key="where" className="conflicts-where" title={about.fullPath}>
          <span className="conflicts-folder">
            In <bdi>{about.folder}</bdi>
          </span>
          {about.parent ? (
            <>
              <span className="conflicts-comma">,</span>
              <PathText path={about.parent} />
            </>
          ) : null}
        </span>,
        about.from ? (
          <span key="from" title={about.fullPath}>
            {about.from}
          </span>
        ) : null,
      ]}
      actions={
        // Not `disabled` while busy: that would drop the focus.
        <button
          type="button"
          className="btn btn--sm conflicts-explain"
          onClick={() => void explain()}
          aria-disabled={busy || undefined}
          aria-label={`${busy ? "Explaining…" : "Explain"} ${about.name}`}
        >
          <Icon name="sparkle" size={14} />
          {busy ? "Explaining…" : "Explain"}
        </button>
      }
      below={
        answer ? <Explanation answer={answer} onOpenSettings={onOpenSettings} /> : undefined
      }
    />
  );
}

export default function Conflicts({ onNavigate }: NavigateProps) {
  const { data, error, loading, reload } = useApi(api.conflicts, "conflicts");
  // Only for the names. Without them the rows show the folder's id.
  const folders = useApi(api.folders, "folders").data;

  useEffect(() => {
    const t = window.setInterval(reload, REFRESH_MS);
    return () => window.clearInterval(t);
  }, [reload]);

  const some = data !== null && data.length > 0;
  return (
    <Screen
      title="Conflicts"
      lead={
        some
          ? "These files were changed in two places before they could sync. Open the folder, keep the copy you want and delete the other."
          : undefined
      }
    >
      {error ? <Notice title="Couldn't load conflicts" message={error} onRetry={reload} /> : null}
      {loading && !data ? <Loading /> : null}

      {some ? (
        <Section title={data.length === 1 ? "1 conflicting file" : `${data.length} conflicting files`}>
          <List>
            {data.map((c) => (
              <ConflictRow
                key={keyOf(c)}
                conflict={c}
                folder={folders?.find((f) => f.id === c.folder_id)}
                onOpenSettings={() => onNavigate?.("settings", "integrations")}
              />
            ))}
          </List>
        </Section>
      ) : null}

      {data?.length === 0 && !error ? (
        <EmptyState
          size="small"
          icon="conflicts"
          title="No conflicts"
          hint="When two devices change the same file before it syncs, both copies are listed here."
        />
      ) : null}
    </Screen>
  );
}
