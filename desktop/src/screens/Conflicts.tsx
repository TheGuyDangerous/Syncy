import { useState } from "react";
import { api, errorMessage, type Conflict, type Folder } from "../lib/api";
import { formatDateTime, parseConflict, splitPath } from "../lib/format";
import type { NavigateProps } from "../lib/navigation";
import { useApi, useRefresh } from "../lib/useApi";
import { EmptyState } from "../components/EmptyState";
import { Icon } from "../components/Icon";
import { List, Row } from "../components/List";
import { Loading } from "../components/Loading";
import { LoadError } from "../components/Notice";
import { PathText } from "../components/PathText";
import { Screen } from "../components/Screen";
import { Section } from "../components/Section";

const REFRESH_MS = 15_000;

type Answer = { kind: "text" | "error"; text: string } | { kind: "off" };

/** `id` is new for every answer, so that the same words twice are heard twice. */
type NumberedAnswer = Answer & { id: number };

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

/**
 * The status element is there before the answer is: a screen reader may say
 * nothing when both arrive together.
 */
function Explanation({
  answer,
  onOpenSettings,
}: {
  answer: NumberedAnswer | null;
  onOpenSettings: () => void;
}) {
  const said = answer && answer.kind !== "error" ? answer : null;
  return (
    <>
      <div role="status">
        {said ? (
          <div key={said.id} className="conflicts-answer">
            {said.kind === "text" ? (
              said.text
            ) : (
              <>
                Turn on the AI assistant to use this.{" "}
                <button type="button" className="btn btn--link" onClick={onOpenSettings}>
                  Open Settings
                </button>
              </>
            )}
          </div>
        ) : null}
      </div>
      {answer?.kind === "error" ? (
        <div key={answer.id} className="conflicts-answer" role="alert">
          <p className="conflicts-failed">Couldn't explain this conflict</p>
          <p className="conflicts-reason">{answer.text}</p>
        </div>
      ) : null}
    </>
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
  const [answer, setAnswer] = useState<NumberedAnswer | null>(null);
  const about = describe(conflict, folder);

  async function explain() {
    if (busy) return;
    setBusy(true);
    const show = (next: Answer) => setAnswer((old) => ({ ...next, id: (old?.id ?? 0) + 1 }));
    try {
      const { text } = await api.explainConflict({
        folder: conflict.folder_id,
        path: conflict.path,
      });
      show({ kind: "text", text });
    } catch (e) {
      const text = errorMessage(e);
      show(text.includes("disabled") ? { kind: "off" } : { kind: "error", text });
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
              <PathText path={about.parent} title={about.fullPath} />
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
      below={<Explanation answer={answer} onOpenSettings={onOpenSettings} />}
    />
  );
}

export default function Conflicts({ onNavigate }: NavigateProps) {
  const conflicts = useApi(api.conflicts, "conflicts");
  const { data, error, loading } = conflicts;
  // Only for the names. Without them the rows show the folder's id.
  const folders = useApi(api.folders, "folders").data;

  useRefresh(conflicts, REFRESH_MS);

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
      <LoadError what="conflicts" from={conflicts} />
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
