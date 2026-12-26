import { open } from "@tauri-apps/plugin-dialog";
import type { Folder } from "../../lib/api";

export const EXAMPLE_PATH = {
  macos: "/Users/you/Documents",
  windows: "C:\\Users\\you\\Documents",
  linux: "/home/you/Documents",
};

export function baseName(p: string) {
  return p.split(/[\\/]/).filter(Boolean).pop() ?? p;
}

export function slugId(name: string, folders: Folder[]) {
  const taken = new Set(folders.map((f) => f.id));
  const base =
    name
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-+|-+$/g, "") || "folder";
  if (!taken.has(base)) return base;
  let n = 2;
  while (taken.has(`${base}-${n}`)) n++;
  return `${base}-${n}`;
}

export async function pickFolder(): Promise<string | null> {
  const dir = await open({ directory: true, multiple: false, title: "Choose a folder to sync" });
  return typeof dir === "string" ? dir : null;
}
