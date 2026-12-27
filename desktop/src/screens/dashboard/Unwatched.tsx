import { SettingRow } from "../../components/SettingRow";
import type { Folder, Status } from "../../lib/api";
import { listNames } from "../../lib/syncWords";

export function Unwatched({ status, folders }: { status: Status; folders: Folder[] }) {
  const unwatched = status.unwatched ?? [];
  if (unwatched.length === 0) return null;
  const names = unwatched.map(({ folder_id: id }) => folders.find((f) => f.id === id)?.label || id);
  const [has, them] = names.length === 1 ? ["has", "it"] : ["have", "them"];
  const why = unwatched.every(({ reason }) => reason.startsWith("more files"))
    ? `${listNames(names)} ${has} too many files and folders to watch.`
    : `Syncy can't watch ${listNames(names)}.`;
  return (
    <SettingRow
      title="Slower sync"
      hint={
        <span title={unwatched[0].reason}>
          {why} Syncy compares {them} every 30 seconds instead.
        </span>
      }
    />
  );
}
