import { Explanation } from "../../components/Explanation";
import { Icon } from "../../components/Icon";
import { Row } from "../../components/List";
import { PathText } from "../../components/PathText";
import { api, type Conflict, type Folder } from "../../lib/api";
import { useAnswer } from "../../lib/useAnswer";
import { describe } from "./describe";

export function ConflictRow({
  conflict,
  folder,
  onOpenSettings,
}: {
  conflict: Conflict;
  folder?: Folder;
  onOpenSettings: () => void;
}) {
  const { busy, answer, ask } = useAnswer(() =>
    api.explainConflict({ folder: conflict.folder_id, path: conflict.path }),
  );
  const about = describe(conflict, folder);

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
          onClick={() => void ask()}
          aria-disabled={busy || undefined}
          aria-label={`${busy ? "Explaining…" : "Explain"} ${about.name}`}
        >
          <Icon name="sparkle" size={14} />
          {busy ? "Explaining…" : "Explain"}
        </button>
      }
      below={
        <Explanation
          answer={answer}
          failed="Couldn't explain this conflict"
          onOpenSettings={onOpenSettings}
        />
      }
    />
  );
}
