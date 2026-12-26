import { useState } from "react";
import { Icon } from "../../components/Icon";
import { Row } from "../../components/List";
import { PathText } from "../../components/PathText";
import { api, errorMessage, type Conflict, type Folder } from "../../lib/api";
import { describe } from "./describe";
import { Explanation, type Answer, type NumberedAnswer } from "./Explanation";

export function ConflictRow({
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
        about.saved ? (
          <span key="saved" title={about.fullPath}>
            {about.saved}
          </span>
        ) : null,
      ]}
      actions={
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
