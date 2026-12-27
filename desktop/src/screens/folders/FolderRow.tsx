import type { ReactNode } from "react";
import { Badge } from "../../components/Badge";
import { Icon } from "../../components/Icon";
import { Row, RowConfirm } from "../../components/List";
import { PathText } from "../../components/PathText";
import type { Folder } from "../../lib/api";
import { DIRECTIONS } from "./directions";

export function FolderRow({
  folder,
  asked,
  removing,
  onAsk,
  onRemove,
  children,
}: {
  folder: Folder;
  asked: boolean;
  removing: boolean;
  onAsk: (id: string | null) => void;
  onRemove: () => void;
  children: ReactNode;
}) {
  const name = folder.label || folder.id;
  return (
    <Row
      icon="folder"
      title={name}
      badges={folder.paused ? <Badge>Paused</Badge> : null}
      detail={<PathText path={folder.path} />}
      meta={DIRECTIONS[folder.direction]?.label ?? folder.direction}
      actions={
        <div className="folders-actions">
          {children}
          <button
            type="button"
            className="icon-btn"
            aria-label={`Remove ${name}`}
            title="Remove"
            aria-expanded={asked}
            onClick={() => {
              if (!removing) onAsk(asked ? null : folder.id);
            }}
          >
            <Icon name="trash" />
          </button>
        </div>
      }
      below={
        asked ? (
          <RowConfirm
            question="Stop syncing? Files stay on disk."
            confirmLabel="Remove"
            busyLabel="Removing…"
            busy={removing}
            onConfirm={onRemove}
            onCancel={() => onAsk(null)}
          />
        ) : null
      }
    />
  );
}
