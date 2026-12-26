import { List } from "../../components/List";
import type { Folder } from "../../lib/api";
import { EditFolderDialog } from "./EditFolderDialog";
import { FolderActions } from "./FolderActions";
import { FolderRow } from "./FolderRow";
import type { FolderEditing } from "./useFolderEdit";
import type { FolderListState } from "./useFolderList";

export function FolderList({
  folders,
  list,
  edit,
}: {
  folders: Folder[];
  list: FolderListState;
  edit: FolderEditing;
}) {
  return (
    <>
      <List label="Folders">
        {folders.map((f) => (
          <FolderRow
            key={f.id}
            folder={f}
            asked={list.confirmId === f.id}
            removing={list.removing}
            onAsk={list.setConfirmId}
            onRemove={() => list.remove(f)}
          >
            <FolderActions
              folder={f}
              onShow={() => void edit.show(f)}
              onPause={() => void edit.setPaused(f, !f.paused)}
              onEdit={(from) => edit.open(f, from)}
            />
          </FolderRow>
        ))}
      </List>
      {edit.editing ? (
        <EditFolderDialog
          folder={edit.editing}
          onClose={edit.close}
          onSaved={edit.saved}
          returnFocusRef={edit.opener}
        />
      ) : null}
    </>
  );
}
