import type { FileVersion } from "../../lib/api";
import { splitPath } from "../../lib/format";

export type Result = { path: string; list: FileVersion[] } | { error: string };

export const fileName = (path: string) => splitPath(path).tail.replace(/^[\\/]/, "");

export function countOf(list: FileVersion[]): string {
  if (list.length === 0) return "No earlier versions";
  return list.length === 1 ? "1 earlier version" : `${list.length} earlier versions`;
}
