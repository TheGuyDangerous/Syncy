import type { VersionedFile } from "../../lib/api";
import { splitPath } from "../../lib/format";

export const fileName = (path: string) => splitPath(path).tail.replace(/^\//, "");

export const versionCount = (n: number) => (n === 1 ? "1 earlier version" : `${n} earlier versions`);

export const fileCount = (n: number) => (n === 1 ? "1 file" : `${n} files`);

export function matching(files: VersionedFile[], query: string): VersionedFile[] {
  const wanted = query.trim().toLowerCase();
  return wanted ? files.filter((f) => f.path.toLowerCase().includes(wanted)) : files;
}
