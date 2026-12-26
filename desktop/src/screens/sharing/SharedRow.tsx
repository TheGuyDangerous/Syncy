import { Row } from "../../components/List";
import type { Problem } from "../../components/Notice";
import { PathText } from "../../components/PathText";
import type { Folder, SharedFolder } from "../../lib/api";
import { AddButton } from "./AddButton";

export function SharedRow({
  folder,
  local,
  onProblem,
  onAdded,
}: {
  folder: SharedFolder;
  local?: Folder;
  onProblem: (problem: Problem | null) => void;
  onAdded: () => void;
}) {
  const { id, label } = folder;
  return (
    <Row
      icon="folder"
      title={label || id}
      detail={[
        label ? (
          <span className="mono" title={id}>
            {id}
          </span>
        ) : null,
        local ? <PathText path={local.path} /> : null,
      ]}
      meta={local ? (local.paused ? "Paused here" : "Syncing here") : null}
      actions={
        local ? null : <AddButton folder={folder} onProblem={onProblem} onAdded={onAdded} />
      }
    />
  );
}
