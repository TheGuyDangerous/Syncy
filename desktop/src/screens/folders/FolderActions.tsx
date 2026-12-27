import { Icon, type IconName } from "../../components/Icon";
import type { Folder } from "../../lib/api";
import { showFolderLabel } from "./showFolder";

function Action({
  icon,
  label,
  name,
  onClick,
}: {
  icon: IconName;
  label: string;
  name: string;
  onClick: (from: HTMLButtonElement) => void;
}) {
  return (
    <button
      type="button"
      className="icon-btn"
      aria-label={name}
      title={label}
      onClick={(e) => onClick(e.currentTarget)}
    >
      <Icon name={icon} />
    </button>
  );
}

export function FolderActions({
  folder,
  onShow,
  onPause,
  onEdit,
}: {
  folder: Folder;
  onShow: () => void;
  onPause: () => void;
  onEdit: (from: HTMLButtonElement) => void;
}) {
  const name = folder.label || folder.id;
  const pause = folder.paused ? "Resume" : "Pause";
  const show = showFolderLabel();
  return (
    <>
      <Action icon="folder-open" label={show} name={`${show}: ${name}`} onClick={onShow} />
      <Action
        icon={folder.paused ? "play" : "pause"}
        label={pause}
        name={`${pause} ${name}`}
        onClick={onPause}
      />
      <Action icon="edit" label="Edit…" name={`Edit ${name}`} onClick={onEdit} />
    </>
  );
}
