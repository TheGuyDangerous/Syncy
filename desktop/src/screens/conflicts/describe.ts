import type { Conflict, Folder } from "../../lib/api";
import { formatDateTime, parseConflict, splitPath } from "../../lib/format";

export function describe({ folder_id, path }: Conflict, folder?: Folder) {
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
