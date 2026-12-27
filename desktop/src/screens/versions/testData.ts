import type { FileVersion, Folder, VersionedFile } from "../../lib/api";

export const folder = (id: string, label: string): Folder => ({
  id,
  label,
  path: `/Users/mira/${id}`,
  direction: "sendreceive",
  paused: false,
  added_at: "",
});

export const file = (path: string, versions = 1, missing = false): VersionedFile => ({
  path,
  versions,
  missing,
});

export const version = (stamp: string, mod_time: string, size: number): FileVersion => ({
  stamp,
  path: `/Users/mira/documents/.syncy-versions/plan~${stamp}.md`,
  mod_time,
  size,
});
